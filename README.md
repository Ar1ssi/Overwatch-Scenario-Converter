# Overwatch Scenario Converter

Unpacked and fixed build of **"scenario converter config"** (hundred's aim trainer importer),
which turns KovaaK's `.sce` scenarios into an Overwatch Workshop script.

| File | What it is |
| --- | --- |
| `scenario converter config.zip` | The original exe, unchanged |
| `scenario converter config (bot size fix).zip` | **Fixed exe:** bots match KovaaK's target sizes, bigger or smaller than the hero |
| `source/` | Everything recovered from the exe (see below) |
| `tools/` | Disassembler, template patcher, verifier |
| `analysis/` | Full annotated disassembly, recovered types, globals, function list |
| `test/` | Two synthetic scenarios (huge target, tiny target) used to check the fix |

## The bot-size fix

The size logic is in the embedded Workshop template, not the Go code. The Go side passes
each target through unchanged: `Rad` = `MainBBRadius`, `Tall` = half of `MainBBHeight`
minus the radius, and near-spheres become spheres. In game, though:

- **Walking hero bots** were scaled by `Min(unit / 0.005, 1) × size%`. That ignores the
  target size, and `Min(…, 1)` let them shrink with the whole scene but never grow.
- **Flying hero bots** had the same cap at 1. Only Wrecking Ball was sized to the target.

Now **every** hero bot is scaled to `2 × (curR + curH) / tall`, which is target height ÷
hero height. `tall` is the hero's real hitbox height, measured with a downward ray cast the
first time the bot spawns, at normal size (flying bots already did this). `curR`/`curH`
already include the scene scale and the Bot size % setting.

Diff of the two template edits: `diff source/embed/original/tmpl_754f80.txt source/embed/tmpl_754f80.txt`.

**Not tested in Overwatch yet.** Checked with the app's command-line mode
(`"scenario converter config" --make out.txt a.sce b.sce`): the generated Workshop code
from the original and fixed exe differs only in those two edits.

## What `source/` contains

The exe is a stripped **Go 1.27.5** program (module `importer`, `package main`, no
third-party dependencies), so it holds no source to extract.

- **Exact, byte-for-byte:** `embed/` holds the Workshop template (`tmpl_754f80.txt`,
  release, and `tmpl_754f90.txt`, with the "Debug line" extras) and the web UI
  (`ui_754fa0.html`). The templates there are the fixed versions; the untouched ones are
  in `embed/original/`. `types.go` has every struct with exact field names, order and
  JSON tags, recovered from Go's runtime type descriptors.
- **Approximate:** `reconstructed/*.go` is Go code decompiled from the machine code, one
  draft per chunk of the original files (build.go, convert.go, room.go, main.go, sce.go,
  settings.go, tape.go, cli.go, win_windows.go). These drafts **do not compile**, some
  functions are stubs, and guesses are marked `// ???`. Read them; don't build from them.

## Rebuilding the fixed exe

The fixed exe is the original plus one extra read-only section (`.rdatfix`) holding the
two fixed templates. The two go:embed string headers in `.data` point at it. No code bytes
change. To make your own template edits:

```sh
# 1. unzip the original exe, then edit source/embed/tmpl_754f80.txt and tmpl_754f90.txt
# 2. build the patched exe
python tools/patch/patch_exe.py "scenario converter config" "fixed.exe" source/embed/tmpl_754f80.txt source/embed/tmpl_754f90.txt
# 3. optional: check the section and pointers
cd tools/verify && go build -o verify.exe . && ./verify.exe ../../fixed.exe ../../source/embed/tmpl_754f80.txt ../../source/embed/tmpl_754f90.txt
```

`tools/patch/fix_template.py <original> <out>` reapplies the bot-size edit to a template.

## Tools

- `tools/godis`: disassembler for stripped Go PE binaries (`go build -o godis.exe .`). It
  finds the pclntab by magic, recovers function names and source lines, and decodes the
  type descriptors behind strings, floats and globals.
  Modes: `funcs`, `dis`, `types`, `alltypes`, `globals`, `typeat`, `hex`.
  `x86asm/` is the Go project's x86 decoder (BSD licence, see `x86asm/LICENSE`).
