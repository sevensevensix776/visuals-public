# Fonts

The 776 look uses **Switzer** by Indian Type Foundry. Its licence (ITF Free Font License) does not let anyone
redistribute the font files, so they are not in this repo.

Get them free from <https://www.fontshare.com/fonts/switzer>, then put these four files in this folder:

```
Switzer-Regular.ttf  Switzer-Italic.ttf  Switzer-Medium.ttf  Switzer-Semibold.ttf
```

`./install.sh fonts` does the copy for you (and installs them for your Mac). Keep the files out of git: they are in `.gitignore`.

Without them everything still renders. You get the system sans-serif (Helvetica Neue, Arial) and text widths are an estimate.

To keep the fonts somewhere else, set `VISUALS_FONT_DIR=/path/to/dir`.

`FjallaOne-Regular.ttf` is open source (SIL Open Font License, see `FjallaOne-OFL.txt`) and stays in the repo.
