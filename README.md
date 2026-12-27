# Overwatch Scenario Converter

Unpacked and fixed build of **"scenario converter config"** (hundred's aim trainer importer),
which turns KovaaK's `.sce` scenarios into an Overwatch Workshop script.

| File | What it is |
| --- | --- |
| `scenario converter config.zip` | The original exe, unchanged |
| `scenario converter config (bot size fix).zip` | **Fixed exe** with every change below |
| `source/` | Everything recovered from the exe (see below) |
| `tools/` | Disassembler, template patcher, verifier |
| `analysis/` | Full annotated disassembly, recovered types, globals, function list |
| `test/` | Two synthetic scenarios (huge target, tiny target) used to check the fix |

All changes are in the embedded Workshop template, made by `tools/patch/fix_template.py`
(each edit is named there). See them with
`diff source/embed/original/tmpl_754f80.txt source/embed/tmpl_754f80.txt`.

**Not tested in Overwatch yet.** Checked with the app's command-line mode
(`"scenario converter config" --make out.txt a.sce b.sce`): the generated Workshop code from
the original and the fixed exe differs only by the template edits, for both the normal and
the debug template.

## Changes

### Bot size matches the KovaaK's target, and heroes keep their own sizes
The Go side passes each target through unchanged (`Rad` = `MainBBRadius`, `Tall` = half of
`MainBBHeight` minus the radius). The template ignored that for hero bots: they were scaled
by `Min(unit / 0.005, 1) × size%`, which could shrink with the scene but never grow.

Now **Soldier: 76** (the default bot, 2 m tall in Overwatch) is made exactly as tall as the
KovaaK's target as drawn in the scene, and every other hero gets the same scale. So Tracer
is still smaller than Reinhardt by the same ratio as in Overwatch. The formula is
`scale = 2 × (curR + curH) / 2 m = curR + curH`. `curR` and `curH` are the target's radius
and half-length in metres, which already include the scene scale and the Size % setting.
The bot therefore shrinks and grows with the scene like everything else, so the target
looks as big from your eyes as it does in KovaaK's.

The 2 m height is Soldier's hurtbox capsule from the
[Melee Hitbox Playground](https://workshop.codes/YASRJ) table, and it's also the template's
own fallback hero height.

Examples at a typical scene scale (0.006 m per KovaaK unit):

| KovaaK target (radius / height) | Height in scene | Soldier's scale |
| --- | --- | --- |
| Built-in Overwatch-sized bot (58 / 320) | 1.92 m | 0.96 |
| Common KovaaK bot (55 / 230) | 1.38 m | 0.69 |
| `test/Big_Target.sce` (150 / 600) | 3.6 m | 1.8 |
| `test/Tiny_Target.sce` (12 / 40) | 0.24 m | 0.12 |

- Round targets in the air: Wrecking Ball is still exactly the ball's size. Other air
  heroes stay at normal size there, as before.
- Tall targets in the air: sized like walking bots.

### New Size and Speed option: "Overwatch"
- **Size: Overwatch** puts the hero at its normal size whatever the target. It still shrinks
  with the whole scene on huge maps, the way the old default did.
- **Speed: Overwatch** makes walking bots move at 100% move speed with the game's own
  acceleration, instead of KovaaK's. Jumps, dashes and flying keep KovaaK's timing.
- Best scores are still only kept at 100% size and speed.

### New bots
- Walking: **Orisa, Mauga, Junker Queen, D.Va, Baby D.Va**. Baby D.Va is D.Va knocked out of
  her mech by damage when she spawns, with her ultimate charge cleared.
- Air: **Jetpack Cat, Orisa**.
- Jetpack Cat is written `Hero(Jetpack Cat)`. If Overwatch rejects the paste over that name,
  it's a one-word fix in `fix_template.py`.

### Movement unlock
- **Why it failed on some heroes:** your eye height depends on your hero. When it was below
  80% of what the scenario needed, the template floated you instead of standing you up, and
  floating locked movement. Tracer's eyes are lower than Bastion's, so she hit this on
  scenarios where Bastion didn't.
- The scene may now shrink to 60% (was 80%) so short heroes stand on the floor.
- Scenarios without a walk area (no readable map, or a spawn outside the area) now use the
  room's walls, or else the whole scene, instead of locking movement.

### Invisible floor for air-spawn scenarios
When the scenario floats you (Fuglaa / XYZ / Voltaic-style air spawns), you can now walk on
an invisible floor at your starting height, if Movement is Unlocked. Every tick your
horizontal speed is set from your movement keys, the same speed as walking, and your height
is held. Workshop can't create real collision, so this is done with impulses. Expect it to
feel slightly less crisp than real ground, because the server applies them.

### "Space used" meter
The app adds a fixed element count for the template. I raised it by an estimated +280
(template), +33 (`walkHero`) and +9 (`flyHero`), so the meter still stops you before the
code gets too big to paste. These are the only code bytes changed in the exe.

## Not possible
- **Walk/strafe animations for bots in the air.** Overwatch only plays the walk and strafe
  animations when a hero stands on the ground and moves itself. Workshop has no action that
  plays an animation, and a hero in the air always shows its in-air pose. Walking bots
  already move with real walking input (`Start Throttle In Direction`), so they animate.
  The exceptions are KovaaK's dashes, where the bot is carried along the exact dash path,
  and running straight into a wall, where it runs in place.
- **New heroes and the Overwatch options in the app's "Default settings" dialog.** Those
  lists are built in the Go code. They're selectable in the in-game menu; adding them to the
  app needs the Go code rebuilt, i.e. a faithful source reconstruction.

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
