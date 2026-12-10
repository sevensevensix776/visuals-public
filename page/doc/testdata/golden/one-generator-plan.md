---
title: One renderer for every page
owner: sample author
status: draft
updated: 2026-11-23
---

# One renderer for every page

This is a plan to send every Markdown file, report and checklist through one renderer, so they all look the same.
Today 12 scripts make a page. 4 use `page md`. 8 do not: 5 fill in a JSON spec and 3 write their own HTML.
Next: a yes on phase 1. It adds golden tests and makes `page` a Go library that other programs import. Nothing you see changes.

:::tiles
12 | places that make a page today
4 | use `page md`
8 | do not
0 | golden HTML tests so far
:::

## The plan in one table

| Phase | What changes | Who changes code | Risk |
|---|---|---|---|
| 1 | Golden tests per block; `page` becomes a package with a thin CLI | page, one caller | Low: CLI output must stay byte-identical |
| 2 | `theme: 776 \| house` front matter, `Width`, `Print`, a PDF path | page only | Low |
| 3 | JSON specs compile to the same blocks | page only; the 5 spec callers keep their JSON | Medium: a spec has kinds that Markdown lacks |
| 4 | The 3 hand-built HTML pages write Markdown and call the library | three small tools | Low per page |

## Showing the same page in an app: recommendation

Show docs in the app as the same HTML the server renders, in a web view, and keep the native renderer for streaming chat.

:::more Tradeoffs: web view of the same HTML vs native rendering
| | Same HTML in a web view (pick) | Native renderer (today) |
|---|---|---|
| Consistency | Identical to the browser: one renderer | Every block is built twice |
| New blocks | Free: a block added in Go shows up in the app | Each new block needs app work and a review |
| Offline | Needs a cache of the last HTML per page | Works offline if the Markdown is cached |
| Streaming | No | Yes |
:::

## Phase 1 decision

> [!ASK]
> **Question:** Start phase 1: golden tests, then make `page` an importable Go library?
> **What it is:** The page renderer becomes a Go package that other programs call directly, instead of starting the `page` program. You see no change in any page.
> **What happened**: Checked today, 2026-11-23: the tests pass (69 tests), but none compares whole HTML, so a refactor can change a page without failing.
> **Proposal**: Before: a viewer forks the `page` binary, and works only if PATH finds it. After: it calls `doc.Render(md, doc.Options{Theme: "776"})` in its own process, and `page md` prints the same bytes.
> **If you say no:** Nothing breaks. Each new block is built in page only, and the app keeps drawing a smaller Markdown.
> **Risk**: The app picks up page changes only when it is rebuilt, while the CLI callers pick them up at once. Cost: about one day.
> **Next**: Reply "go phase 1". The goldens come first (one commit), then the package move (one commit, goldens unchanged).
> **Who:** Sam

:::more The target library

```go
package doc

type Options struct {
    Theme string // "776" (default) | "house"
    Width string // "wide" (default) | "narrow" | "sheet"
    Print bool   // print CSS: no hovers, every :::more open, page breaks
    Dir   string // where src= data files and local images resolve
}

func Render(md []byte, o Options) ([]byte, error) // one self-contained HTML page
```

:::

:::more What not to do

- Do not change a golden file to make a test pass without reading the diff.
- Do not add a second renderer for a new block.
- Do not keep a copy of the CSS in a caller.

:::
