# Doc shape (the standard for a new doc)

Every doc meant to be read is written in this shape, so it renders
as a page with the same look and he can skim it, decide, and open detail only when he wants it.
Check a doc with `page md --check FILE` (exit 1 and a list of what is missing). Render with `page md FILE`.

1. **Front matter.** Four keys, at the top between `---` lines: `title`, `owner` (who keeps it true), `status`
   (`draft`, `active`, `decided`, `shipped`, `superseded` or `history`; `current` is an alias of `active`), `updated` (`YYYY-MM-DD`).
2. **One `# Title` heading**, then a **3-line short version**: exactly three non-empty lines right under it, with no
   blank line between them. Line 1: what this is. Line 2: where it stands. Line 3: what is needed or what comes next.
3. **Decisions as `[!ASK]`** callouts. Write the block form: `> [!ASK]`, then one bold label per line with bullets under it.
   Each holds the four labels in this order: `**What happened**`, `**Proposal**`, `**Risk**`, `**Next**`. One decision per
   callout; a real item (name, number, date) in What happened. The card shows "Decision", the Question as headline, one row
   per label, and the Next row with the quoted reply words (`Say "build skills" ...`) as a copyable chip. A one-sentence-per-bullet
   value reads best; a long one-line value is cut into bullets by sentence. The inline form (`[!ASK] ... [/!ASK]`, or all labels
   in one paragraph) still renders as the same card, but `page md --check` warns on it.
   **Six fields (new docs, from 2026-11-27).** A decision says: what it is (one plain sentence), what changes for whom
   (a real before and after), what was checked live (with proof), what happens on a no, risk and cost, and the pick with
   the reply word. Add two bold labels to the four. Write each as a bullet inside a row, so the card draws it in that row:

   ```
   > [!ASK]
   > **Question:** Move the filters above the table?
   > **What happened**
   > - **What it is:** The list page puts its filters where you see them first.
   > - Checked 2026-11-27 on the test page: the filters start below row 40.
   > **Proposal**
   > - Before: filters under the table. After: filters above it. My pick: move them.
   > - **If you say no:** The page stays as it is.
   > **Risk**
   > - The table starts 48 px lower. About one hour of work.
   > **Next**
   > - Reply "go filters".
   ```

   `page md --check` warns (it does not fail) when a decision in a doc with `updated` 2026-11-27 or later lacks one of
   the six. The warning month ends 2026-12-27; the check stays a warning until someone decides otherwise. A four-label
   decision stays valid.
   Optional labels, same bold-label syntax, anywhere in the callout: `**Question:**` (the headline; default is the
   first sentence of the Proposal), `**Who:**` and `**When:**` (shown as "Decision · who · when"; left out if absent).
   The page header shows only status, updated and owner; `use_when`, `area`, `kind` stay in front matter for agents.
4. **Detail goes under `:::more Title`** blocks (closed with `:::`). A doc over 120 lines needs at least one.
   Nothing is deleted to fit the shape: what does not belong in the short version moves under `:::more`.
5. **Other extensions are optional:** `:::tiles` for numbers, `> [!RISK]`, `> [!DONE]`, `> [!NOTE]`, `[[text|context]]`
   hovers, `@org:Name` and `ENG-123` links, livedoc values. Sample: `testdata/page-md-extensions-sample.md`.
   `:::timeline`, `:::hours` and `:::decisions` (rows with filter chips) take plain lines; syntax in README, "Blocks from
   the spec". `:::decisions` is a list to read and filter; a decision for a person to answer is still `[!ASK]`.
   **Status chips and `:::tracker`** (2026-12-04): a table cell that holds only `{Done}` draws a pill. Words (case ignored):
   green `Done Live Working Passed Shipped Decided`; amber `Held Blocked Waiting Review Needs me`; grey `Idle Parked Draft Open Todo`;
   red `Failed Broken Stopped`. Any other `{Word}` stays plain text. `:::tracker Title` takes one `item | state | next | owner`
   line per row, draws a count by state on top and the owner as initials, and shows a failure box for a state off the list;
   `page md --check` reports it. Sample: `doc/testdata/page-md-chips-sample.md`. Colours follow a status-badge palette once
   you pick one (one edit in `doc/chips.go`).
6. **Numbers that change come from data blocks, not pasted text.** `:::chart line|bar`, `:::table` (sortable,
   filterable) and `:::tiles src=` read a data file next to the doc (`src=data/x.json` or `.csv`) or inline CSV.
   Each block prints its source and "as of"; a failed source prints "Unknown" and its reason, never a zero. A doc
   that must stay fresh names its data command in front matter (`run:`, `every:`, `out:`) and lives in
   `~/Library/Application Support/page/live/`, where a scheduler runs `page refresh --due` to re-run and re-render it.
   Sample: `testdata/datablocks/index.md`. Syntax: README, "Data blocks".

7. **A chart from SQL, for an agent (the chart spec).** Write one `:::query` and one block that reads it. Name the
   query's source on the front matter `sources:` line. The SQL picks and counts; the block only says how to draw.
   Every field, and nothing else:

   | Field | Values | Default |
   |---|---|---|
   | type | `line` (a trend over time) or `bar` (counts per day or per thing), a bare word | none: required |
   | `query=` | the name of a `:::query` in the same doc (or `src=` a data file) | none |
   | `x=` | the column along the bottom | the first column |
   | `y=` | the number column, or `"A,B"` for one series each | every number column |
   | `series=` | a column whose values become the series (long rows: x, series, y); takes one `y=` | none |
   | `top=` | how many series keep a colour, 1 to 4; the rest sum into a grey "Other" | 4 |
   | `sort=` | a column to order the rows by; add the bare word `desc` to flip | the SQL's order |
   | `limit=` | keep the first N x values | all |
   | `title=`, `unit=` | the caption (it also makes the link `#slug`), the unit in the hover | none |

   Rules: name columns in the SQL with `AS "Readable name"`, since the column names are the legend and the table
   heads. Order the rows in the SQL (`ORDER BY`). Return at most 5,000 rows; group or limit in the SQL. Use `:today`
   (the Pacific date) for a window, never a pasted date. Read-only: one `SELECT`, no `;`, no comments. Run it with
   `page query DOC.md`, then `page md --check DOC.md` (it catches a `query=` with no `:::query` and a source the
   front matter does not list).

   Example 1, one series per day (a bar per day):

   ```
   :::query mcp-requests source=cwlogs
   SELECT substr(timestamp,6,5) AS "UTC day", count(*) AS "MCP requests"
   FROM logs
   WHERE service='api' AND timestamp >= date(:today,'-13 days')
     AND message LIKE '%"event":"mcp_request"%'
   GROUP BY "UTC day" ORDER BY "UTC day"
   :::

   :::chart bar query=mcp-requests title="MCP requests per day" unit=requests
   :::
   ```

   Example 2, long rows with a series column (one line per client, top 3 plus Other):

   ```
   :::query by-client source=cwlogs
   SELECT substr(timestamp,6,5) AS Day,
          coalesce(json_extract(message,'$.userAgent'),'(none)') AS Client, count(*) AS Requests
   FROM logs
   WHERE service='api' AND timestamp >= date(:today,'-6 days')
     AND message LIKE '%"event":"mcp_request"%' AND json_valid(message)
   GROUP BY Day, Client ORDER BY Day
   :::

   :::chart line query=by-client x=Day series=Client y=Requests top=3 title="MCP requests by client" unit=requests
   :::
   ```

What the check enforces: the four keys (and a valid `updated` date), exactly one H1, the 3-line short version, every
`[!ASK]` complete and in order, every `:::` block closed, at least one `:::more` in a doc over 120 lines, every
`:::query` well formed with its source on the `sources:` line, and every `query=` naming a `:::query`.
Warnings (do not fail): a decision in a new doc without all six fields, an inline ASK, several labels in one paragraph, a short-version line over 60 words (use bullets).
It does not judge the writing.

## UI smells (2026-12-06)

Our own words for the rules in [LLM UI Smells & How to Avoid Them](https://gist.github.com/birep/bb865b2799d3f86d55fde62d7911afbb). They apply to every page this tool draws (morning page, evening desk, night-shift report, ship pages, all docs).

1. **Every flourish has a job.** An animation, gradient, shadow or border shows a state, a level of importance or the one action to take. If it does none, cut it. "It looked plain" is not a job.
2. **No label stamped above a heading.** No small uppercase or monospace tag, no `01 //` number. The heading says what the section is. A date or build time stays only when it tells the reader something, in normal type, in the header row.
3. **Read every string as the person who opens the page.** Leave out stacks, prompts, file paths, order ids, shas, JSON keys, "(proof: ...)" tails and the server's own state ("Not processed yet"). Proof goes in a detail block.
4. **A badge marks a state that is not the default** (Failed, Waiting on you). Nothing says "Active" or "Live" for what is always so. Only work in flight may move.
5. **One accent, flat.** Neutrals plus the 776 purple. No gradient where a solid works, no glow, no glass.
6. **No card inside a card, no tiny tabs.** Spacing, rules and type size make the order.
7. **No emoji in a heading or control, one icon set.** Pictures that carry meaning (the weather glyphs) come from the page's own set.
8. **Plain copy.** Say what the thing does. No Elevate, Supercharge, Unleash, Streamline, Empower, Seamless. A hint never repeats its button. A disabled button keeps its name, not an instruction.
9. **Match the subject.** A money page looks like a ledger, not a landing page.

**Pre-ship check:** why does each flourish exist; any eyebrow; any badge on a normal state; any internal in a string; copy voice; any nested box; any emoji.

**What the check fails on** (`page md --check` for a doc, `page check` and `page render` for a spec; a doc with front matter is not published until it passes). It reads headings, `:::more` titles and the 3-line short version in a doc; in a spec, the heading, eyebrow, lede, stat labels, section headings, and accordion and decision titles and sub lines:
- an emoji or dingbat (check marks too);
- a hype word: elevate, supercharge, unleash, streamline, empower, seamless, cutting-edge, next-generation, revolutionize, game-changing, command center (not "unlock" or "transform": they also mean real things);
- an uppercase numbered or `//` label (`01 // OVERVIEW`);
- an absolute file path (`/Users/...`, `~/...`), a `(proof: ...)` tail, a line that is only a sha, a JSON key (`"name":`).
The body text of a doc is not checked. The other rules (flat, nested boxes, badges, matching the subject) are review rules.

The renderer follows the list: the header line (`.eyebrow`) is now sentence-case muted text in the header row, and the reply chip on a decision card uses the page font, not monospace.

## Dense list items (2026-12-06)

A QA report was too dense to scan: a list item that packs where, what and the fix into one run-on cannot be scanned.

**The rule.** A list item outside `:::more` FAILS `page md --check` when it has more than 30 words or more than 2 inline code chips. The hint: split into a bold label (6 words or fewer) and one line of problem; then sub-bullets `Where:` and `Fix:`. Put longer detail under `:::more`, where nothing is counted. Wrapped lines of one item count together; code fences are skipped. The same limits apply to the list items of a hand-written JSON spec (`page check`, `page render`): section lists, accordion, card and shot bodies. Generated day pages are not checked (their items come from live data).

**Scope.** Only a doc with front matter `updated:` on or after 2026-12-06 is checked. Run over 334 sample Markdown docs, 132 would fail with no date gate, so older docs are left alone until someone edits them. Thresholds are the constants in `doc/density.go`.

**Exempt.** A list item that is only a verbatim quote (optional bold label, then “...”): splitting it changes what was said. A JSON spec a job builds from live data renders with `page render --generated` (or `"generated": true`): its dense items print as stderr warnings and never fail the page.

Before (item 2 of the QA report, 38 words, 2 chips):

```
1. A real 776 person. `brief-today` and `brief-today-slow`: "Host the portfolio founder dinner ... Asked by Jordan Lee". She is on the real team (Events lead). Fix: rename her in the seed, re-record both.
```

After (label, then Where and Fix):

```
1. **Real 776 person on screen** — Jordan Lee (Events lead)
   - Where: `brief-today`, `brief-today-slow`
   - Fix: rename in the seed, re-record both
```

Table cells follow the same spirit (short cells, detail in a fold) but are a review rule, not a check.
