---
name: image-gen
description: Make a doodle, icon or illustration in the 776 style. For an image to post, use /infographic. For boxes and arrows, use /diagram.
allowed-tools: Bash(visuals-image:*), Bash(visuals-style:*), Bash(image-gen-go:*)
argument-hint: "<subject>" [--style lowfi|sketch|line]
---

# Pictures

```bash
visuals-image "$ARGUMENTS"
```

That makes a doodle, at medium quality, landscape, about $0.01. If the user gave no subject, ask for one.

- `--style sketch` or `--style line` for another look. It must come right after the subject. `visuals-style` lists the styles.
- `--ref old.png` edits an existing image. To change one part, use it instead of a full redraw: a redraw shifts the whole scene.
- Default model is Flare 2.5, about $0.012 an image. Flare 2.6 costs 3x; reasons are in `image-gen/README.md`.
- `-o name.png` names the file. Output goes to `$(visuals-root)/image-gen/output/`.
- Describe the subject only. The style text adds the colours and "no text".
- `image-gen-go spend` shows what calls cost.

Never draw a real person. Models get likenesses wrong. Use a simple generic figure and say why.

Show the user the file path. If every model fails, report each model's reason, not just "it failed". Raw `image-gen-go` is for anything outside the 776 look; its flags are in `$(visuals-root)/image-gen/README.md`.
