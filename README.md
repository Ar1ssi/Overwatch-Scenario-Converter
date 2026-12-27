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

Now bots are matched to the target's **width**. Overwatch can only scale a hero evenly, so
width and height can't both match. Width is what sets tracking difficulty: Voltaic's
Novice, Intermediate and Advanced Ground differ only in radius, while the height stays 300.
An earlier version matched height, so those three came out identical.

**Soldier: 76** (the default bot) is made exactly as wide as the KovaaK's target as drawn in
the scene, and every other hero gets the same scale, so Tracer is still smaller than
Reinhardt by the same ratio as in Overwatch. Soldier is taken as 0.35 m to each side, the
template's own Overwatch-sized bot (radius 58 at the usual 0.006 m per unit), so
built-in scenarios stay at about normal size. The formula is `scale = curR / 0.35 m`.
`curR` is the target's radius in metres, which already includes the scene scale and the
Size % setting. The bot therefore shrinks and grows with the scene like everything else.

The size is worked out in `spawnTarget`, at the start of every run and for every next target.
Walking bots follow it every frame (`Start Scaling Player` with Reevaluation on), so when a
scenario rotates through bots of different widths, like the three in each Voltaic Ground
scenario, each one gets its own size. Every bot first clears any scale left over from an
earlier bot or life (`Stop Scaling Player`), since a scale can carry over a respawn.

**Checking it in game:** turn on "Debug line" in the app's Default settings. A second debug
line then shows the bot's hero, the scale asked for, its measured height (live), its real
speed and the speed it should have, and the Size/Speed menu positions.

Examples at a typical scene scale (0.006 m per KovaaK unit):

| KovaaK target | Radius | Soldier's scale |
| --- | --- | --- |
| Built-in Overwatch-sized bot | 58 | 0.99 |
| VT Ground Novice S5 (3 bots) | 47.6 / 49.4 / 56 | 0.82 / 0.85 / 0.96 |
| VT Ground Intermediate S5 (3 bots) | 40.8 / 43.7 / 48 | 0.70 / 0.75 / 0.82 |
| VT Ground Advanced S5 Hard (3 bots) | 29.75 / 33.25 / 35 | 0.51 / 0.57 / 0.60 |
| `test/Big_Target.sce` | 150 | 2.6 |
| `test/Tiny_Target.sce` | 12 | 0.21 |

- Round targets in the air: Wrecking Ball is still exactly the ball's size. Other air
  heroes stay at normal size there, as before.
- Tall targets in the air: sized like walking bots.

### Play any hero
The trainer used to lock you to Soldier: 76. Every hero is allowed now; pick one in the
normal hero select. Whenever you (re)spawn, the trainer puts its button and movement locks
back on, and during a run it puts you back where you were standing, as the old lock rule
did after forcing Soldier.

Secondary fire works during countdowns and runs now, like primary fire, so Widowmaker,
Ashe and Ana can scope. It used to be blocked to stop Soldier's rockets. In the menu both
are still blocked, and right click still steps back through options.

### New option: Accel
A new menu option, alone in a third row under the others, switches between **Accel:
KovaaK's** (the default) and **Accel: Overwatch**.
- Overwatch: walking bots keep KovaaK's top speed, and the Speed % setting, but speed up,
  slow down and turn with the game's own near-instant acceleration instead of KovaaK's.
- Speed: Overwatch already uses the game's acceleration.
- "Reset options" turns Accel back to KovaaK's.
- Best scores are only kept with KovaaK's acceleration.
- Hovering and flying bots aren't affected; their acceleration is part of the KovaaK's path
  they follow.

### Scoring: headshots count twice, misses count nothing
The score is time on target × 391.3: shots landed × your weapon's time between shots, at
most the time you held fire.
- Every shot that lands a headshot now adds its time once more, so a headshot is worth
  twice a body shot. It's counted once per shot, so shotgun pellets don't stack.
- Missed shots add nothing and take nothing away.
- The "On target %" accuracy line still shows hits against the time you held fire, so
  misses lower it. It doesn't count headshots twice.
- Kill-goal runs, scored by the time left, are unchanged.

### New Size and Speed option: "Overwatch"
- **Size: Overwatch** puts every hero at exactly its own normal size (scale 1.0), whatever the
  target and the scene scale. Walking and flying bots alike, Wrecking Ball included.
- **Speed: Overwatch**
  - Walking bots move at 100% move speed, set again every tick, with the game's own
    acceleration instead of KovaaK's.
  - Hovering and flying bots: the bot's top speed becomes a normal Overwatch walk
    (5.5 m/s), and the rest of its movement scales with it. That covers flying, hovering,
    jumps and dashes. This is worked out per target, from its KovaaK's top speed.
- Best scores are still only kept at 100% size and speed.

### New bots
- Walking: **Orisa, Mauga, Junker Queen, D.Va, Baby D.Va**. Baby D.Va is D.Va knocked out of
  her mech by damage when she spawns, with her ultimate charge cleared.
- Getting out of the mech takes longer than the 1 second countdown. Picking Baby D.Va in the
  menu switches the countdown to 3 seconds, and the 1 second countdown can't be turned on
  while she's picked.
- Air: **Jetpack Cat, Orisa**.
- Jetpack Cat is written `Hero(Jetpack Cat)`. If Overwatch rejects the paste over that name,
  it's a one-word fix in `fix_template.py`.

### Movement unlock
- **Why it failed on some heroes:** your eye height depends on your hero. When it was below
  80% of what the scenario needed, the template floated you instead of standing you up, and
  floating locked movement. Tracer's eyes are lower than Bastion's, so she hit this on
  scenarios where Bastion didn't.
- The scene may now shrink to 60% (was 80%) so short heroes stand on the floor.
- **No walls when unlocked.** Unlocked movement no longer keeps you inside the KovaaK's walk
  area. You can walk anywhere; only Overwatch's own chamber walls stop you. Your walking
  speed still comes from the scenario (a normal 5.5 m/s walk if it doesn't set one). Being
  more than 1.5 m above or below your standing height still puts you back. This also means
  scenarios without a walk area (no readable map, or a spawn outside the area) no longer
  lock movement.
- The bot still stays inside the KovaaK's room, so if you walk out of the room it won't
  follow you out.

### Invisible floor for air-spawn scenarios
When the scenario floats you (Fuglaa / XYZ / Voltaic-style air spawns), you can now walk on
an invisible floor at your starting height, if Movement is Unlocked. Every tick your
horizontal speed is set from your movement keys, the same speed as walking, and your height
is held. Workshop can't create real collision, so this is done with impulses. Expect it to
feel slightly less crisp than real ground, because the server applies them.

### "Space used" meter
The app adds a fixed element count for the template. I raised it by an estimated +400
(template), +55 (`walkHero`) and +20 (`flyHero`), so the meter still stops you before the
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
