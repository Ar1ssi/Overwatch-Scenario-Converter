# Applies all template changes to an ORIGINAL workshop template.
#   python fix_template.py <original template> <output template>
# Every edit must match exactly once, or the script stops without writing.
import sys

src, dst = sys.argv[1], sys.argv[2]
t = open(src, 'rb').read().decode('utf-8')

EDITS = []
def edit(name, old, new, times=1):
    EDITS.append((name, old, new, times))

# ---------------------------------------------------------------- hero lists
# Appended at the end so the app's saved default indexes still mean the same hero.
# botList 15 = D.Va in her mech, 16 = Baby D.Va (same hero, knocked out of the mech).
edit('lists: size/speed get an "Overwatch" entry (index 6)',
     'Set Global Variable(pctList, Array(50, 75, 100, 125, 150, 200));',
     'Set Global Variable(pctList, Array(50, 75, 100, 125, 150, 200, 100));')
edit('lists: new walking bots',
     'Hero(Echo), Hero(Reinhardt), Hero(Roadhog), Hero(Winston)));',
     'Hero(Echo), Hero(Reinhardt), Hero(Roadhog), Hero(Winston), Hero(Orisa), Hero(Mauga), Hero(Junker Queen), Hero(D.Va), Hero(D.Va)));')
edit('lists: new air bots',
     'Hero(Pharah), Hero(Mercy), Hero(Winston)));',
     'Hero(Pharah), Hero(Mercy), Hero(Winston), Hero(Jetpack Cat), Hero(Orisa)));')

# ---------------------------------------------------------------- menu
edit('menu: size text',
     'Custom String("Size: {0}%", Value In Array(Global.pctList, Global.sizeI))',
     'If-Then-Else(Compare(Global.sizeI, ==, 6), Custom String("Size: Overwatch"), Custom String("Size: {0}%", Value In Array(Global.pctList, Global.sizeI)))')
edit('menu: speed text',
     'Custom String("Speed: {0}%", Value In Array(Global.pctList, Global.speedI))',
     'If-Then-Else(Compare(Global.speedI, ==, 6), Custom String("Speed: Overwatch"), Custom String("Speed: {0}%", Value In Array(Global.pctList, Global.speedI)))')
edit('menu: bot text',
     'Custom String("Bot: {0}", Value In Array(Global.botList, Global.botI))',
     'If-Then-Else(Compare(Global.botI, ==, 16), Custom String("Bot: Baby D.Va"), Custom String("Bot: {0}", Value In Array(Global.botList, Global.botI)))')
edit('menu: size cycles through 7',
     'Set Global Variable(sizeI, Modulo(Add(Add(Global.sizeI, Global.step), 6), 6));',
     'Set Global Variable(sizeI, Modulo(Add(Add(Global.sizeI, Global.step), 7), 7));')
edit('menu: speed cycles through 7',
     'Set Global Variable(speedI, Modulo(Add(Add(Global.speedI, Global.step), 6), 6));',
     'Set Global Variable(speedI, Modulo(Add(Add(Global.speedI, Global.step), 7), 7));')
edit('menu: size help',
     'Custom String("Bot size. Best scores are only kept at 100%.")',
     'Custom String("Bot size, matched to the KovaaK\'s target. Overwatch: the hero\'s normal size. Best scores only at 100%.")')
edit('menu: speed help',
     'Custom String("Bot speed. Best scores are only kept at 100%.")',
     'Custom String("Bot speed, as in KovaaK\'s. Overwatch: the hero walks at its normal speed. Best scores only at 100%.")')
edit('menu: movement help',
     'Custom String("Unlocked: walk around inside the area KovaaK\'s gives you. Only in scenarios where you stand on the ground.")',
     'Custom String("Unlocked: walk anywhere, no walls hold you in. In the air you walk on an invisible floor.")')
# Best scores: only at 100% (index 2), so the Overwatch entries don't count either
edit('scores: size must be 100%',
     'Compare(Value In Array(Global.pctList, Global.sizeI), ==, 100)',
     'Compare(Global.sizeI, ==, 2)')
edit('scores: speed must be 100%, with KovaaK acceleration',
     'Compare(Value In Array(Global.pctList, Global.speedI), ==, 100)',
     'And(Compare(Global.speedI, ==, 2), Not(Global.owAccel))')

# ---------------------------------------------------------------- movement
# Short heroes (Tracer) have low eyes: the scene may now shrink to 60% (was 80%)
# to fit them standing, instead of floating them and locking movement.
edit('movement: stand on the floor for short heroes too',
     'If(Compare(Divide(Subtract(Global.eyeH, 0.15), First Of(Global.sc)), >=, Multiply(Global.unit, 0.8)));',
     'If(Compare(Divide(Subtract(Global.eyeH, 0.15), First Of(Global.sc)), >=, Multiply(Global.unit, 0.6)));')
# Unlocked movement has no walls: the walk area is made unlimited (99999 units each
# way and round-area radius), so holdPlayer never slows you down, pushes you back or
# puts you back at an edge. Only the walking speed still comes from KovaaK's
# (sc[11][5] when the scenario has one, else a normal 5.5 m/s walk). The "fell" check
# (more than 1.5 m above or below your standing height) still puts you back up.
# Works the same when floating, on the invisible floor.
edit('movement: no walls when unlocked, also when floating',
     '''        Set Global Variable(free, And(And(Global.moveOn, Compare(Global.lift, ==, 0)), Compare(Count Of(Value In Array(Global.sc, 11)), >, 0)));
        If(Global.free);
            Set Global Variable(pTmp, Mapped Array(Value In Array(Global.sc, 11), Multiply(Current Array Element, Global.unit)));
''',
     '''        "Unlocked movement: no walls, walk anywhere. Only the walking speed comes from KovaaK's"
        Set Global Variable(pTmp, Array(-99999, 99999, -99999, 99999, 99999, If-Then-Else(Compare(Count Of(Value In Array(Global.sc, 11)), >, 5), Value In Array(Value In Array(Global.sc, 11), 5), 0)));
        Set Global Variable(free, Global.moveOn);
        If(Global.free);
            Set Global Variable(pTmp, Mapped Array(Global.pTmp, Multiply(Current Array Element, Global.unit)));
''')
edit('movement: invisible floor when floating',
     '''            Apply Impulse(Global.P, Global.aim, Magnitude Of(Global.aim), To World, Incorporate Contrary Motion);
        End;
        Set Global Variable(aim, Facing Direction Of(Global.P));
''',
     '''            Apply Impulse(Global.P, Global.aim, Magnitude Of(Global.aim), To World, Incorporate Contrary Motion);
        End;
        "Floating: an invisible floor at the starting height. The keys set the speed right away, like walking, and the height is held"
        If(Compare(Global.lift, >, 0));
            Set Global Variable(aim, Multiply(Facing Direction Of(Global.P), Vector(1, 0, 1)));
            Set Global Variable(aim, Add(Multiply(Normalize(Global.aim), Z Component Of(Throttle Of(Global.P))), Multiply(Normalize(Vector(Z Component Of(Global.aim), 0, Multiply(-1, X Component Of(Global.aim)))), X Component Of(Throttle Of(Global.P)))));
            Set Global Variable(aim, Multiply(Normalize(Global.aim), Multiply(Min(Magnitude Of(Global.aim), 1), Multiply(If-Then-Else(Compare((Global.P).setPct, >, 0), (Global.P).setPct, (Global.P).speedPct), 0.055))));
            Set Global Variable(aim, Subtract(Add(Global.aim, Vector(0, Multiply(Subtract(Y Component Of(Global.stand), Y Component Of(Position Of(Global.P))), 8), 0)), Velocity Of(Global.P)));
            If(Compare(Magnitude Of(Global.aim), >, 0.05));
                Apply Impulse(Global.P, Global.aim, Magnitude Of(Global.aim), To World, Incorporate Contrary Motion);
            End;
        End;
        Set Global Variable(aim, Facing Direction Of(Global.P));
''')

# ---------------------------------------------------------------- bot size
# Bots are matched to the target's WIDTH. Overwatch can only scale a hero evenly, so
# width and height can't both match, and width is what sets tracking difficulty
# (Voltaic's Novice/Intermediate/Advanced differ only in radius; height stays 300).
# Soldier: 76 is taken as 0.35 m to each side, which is the template's own
# Overwatch-sized bot (radius 58 at the usual 0.006 m per unit), so built-in
# scenarios stay at about normal size. He is made as wide as the target and every
# other hero gets the same scale, so heroes keep their real size differences:
#   scale = curR / 0.35   (curR is in metres, including scene scale and Size %)
# Size "Overwatch" = the old behaviour: normal size, shrunk only with the whole scene.
# Worked out in spawnTarget (every run and every next target) and re-applied there,
# so bots of different widths in one scenario each get their own size.
edit('size: new global for the bot scale',
     '        111: locksAt\n    player:\n',
     '        111: locksAt\n        112: goScale\n    player:\n')
edit('size: worked out for every target',
     '        Set Global Variable(curH, Multiply(Multiply(Value In Array(Global.bot, 1), Global.unit), Global.dTmp));\n',
     '''        Set Global Variable(curH, Multiply(Multiply(Value In Array(Global.bot, 1), Global.unit), Global.dTmp));
        "Bot size: Soldier (0.35 m to each side) is as wide as the target, other heroes get the same scale. Size Overwatch: exactly the hero's normal size. Walking bots follow this every frame"
        Set Global Variable(goScale, If-Then-Else(Compare(Global.sizeI, ==, 6), 1, Divide(Global.curR, 0.35)));
        "Speed Overwatch: this bot's top speed becomes a normal Overwatch walk (5.5 m/s), the rest of its movement (flying, hovering, jumps, dashes) scales with it"
        If(Compare(Global.speedI, ==, 6));
            Set Global Variable(pace, If-Then-Else(Compare(Multiply(Value In Array(Global.bot, 3), Global.unit), >, 0.5), Divide(5.5, Multiply(Value In Array(Global.bot, 3), Global.unit)), 1));
        End;
''')
edit('size: walking bots',
     '''        "Huge maps: everything is drawn smaller, so the hero is too"
        If(And(Compare(Multiply(Min(Divide(Global.unit, 0.005), 1), Value In Array(Global.pctList, Global.sizeI)), !=, 100), Compare(Value In Array(Global.sc, 2), ==, 1)));
            Start Scaling Player(Event Player, Divide(Multiply(Min(Divide(Global.unit, 0.005), 1), Value In Array(Global.pctList, Global.sizeI)), 100), False);
        End;
''',
     '''        "Start from normal size: a scale from an earlier bot or life can stay on"
        Stop Scaling Player(Event Player);
        "Walking bots: as wide as the KovaaK's target (goScale, from spawnTarget), followed every frame"
        If(Compare(Value In Array(Global.sc, 2), ==, 1));
            Start Scaling Player(Event Player, Global.goScale, True);
        End;
''')
edit('size: flying bots',
     '''        "Round targets: as big as in KovaaK's. Others: normal size, shrunk only as much as the whole scene"
        Set Player Variable(Global.b, goSize, If-Then-Else(Compare(Hero Of(Global.b), ==, Hero(Wrecking Ball)), Divide(Multiply(2, Add(Global.curR, Global.curH)), (Global.b).tall), Divide(Multiply(Min(Divide(Global.unit, 0.006), 1), Value In Array(Global.pctList, Global.sizeI)), 100)));
''',
     '''        "Wrecking Ball: exactly as big as a round target. Other heroes on round targets: normal size. Tall targets: Soldier as wide as the target, others the same scale. Size Overwatch: exactly normal size"
        Set Player Variable(Global.b, goSize, If-Then-Else(Compare(Global.sizeI, ==, 6), 1, If-Then-Else(Compare(Hero Of(Global.b), ==, Hero(Wrecking Ball)), Divide(Multiply(2, Add(Global.curR, Global.curH)), (Global.b).tall), If-Then-Else(Compare(Global.curH, ==, 0), Divide(Multiply(Min(Divide(Global.unit, 0.006), 1), Value In Array(Global.pctList, Global.sizeI)), 100), Divide(Global.curR, 0.35)))));
''')

# ---------------------------------------------------------------- bot speed
# Speed "Overwatch": walking bots move at 100% move speed with the game's own
# acceleration. Jumps, dashes and flying keep KovaaK's timing at 100%.
edit('speed: Overwatch move speed',
     'Set Player Variable(Event Player, goPct, Divide(Multiply(Multiply(Multiply(100, Value In Array(Global.bot, 3)), Global.pace), Global.unit), 5.5));',
     'Set Player Variable(Event Player, goPct, If-Then-Else(Compare(Global.speedI, ==, 6), 100, Divide(Multiply(Multiply(Multiply(100, Value In Array(Global.bot, 3)), Global.pace), Global.unit), 5.5)));')
edit("speed: Overwatch skips KovaaK's acceleration",
     '''        If(Not((Global.P).pinned));
            "Speeds up, slows down and turns around as fast as in KovaaK's. The hero then walks at that speed"
''',
     '''        "Speed Overwatch or Accel Overwatch: the hero speeds up, slows down and turns the game's own way"
        If(Or(Compare(Global.speedI, ==, 6), Global.owAccel));
            Set Player Variable(Global.P, walkV, Multiply(Velocity Of(Global.b), Vector(1, 0, 1)));
        End;
        "Speed Overwatch: and at the hero's normal speed"
        If(Compare(Global.speedI, ==, 6));
            Set Move Speed(Global.b, 100);
        End;
        If(And(Not((Global.P).pinned), And(Compare(Global.speedI, !=, 6), Not(Global.owAccel))));
            "Speeds up, slows down and turns around as fast as in KovaaK's. The hero then walks at that speed"
''')
edit('speed: Overwatch skips the speed nudge',
     'If(And(And(And(Not(Or((Global.P).resting, (Global.P).blocked)), ',
     'If(And(And(And(And(Compare(Global.speedI, !=, 6), Not(Or((Global.P).resting, (Global.P).blocked))), ')

# ---------------------------------------------------------------- Baby D.Va
edit('bots: Baby D.Va',
     '''        Disable Nameplates(Global.P, Event Player);
''',
     '''        Disable Nameplates(Global.P, Event Player);
        "Baby D.Va: knock her out of the mech, and no calling it back"
        If(And(Compare(Global.botI, ==, 16), Compare(Hero Of(Event Player), ==, Hero(D.Va))));
            Wait(0.25, Ignore Condition);
            Damage(Event Player, Null, 100000);
            Wait(0.25, Ignore Condition);
            Set Ultimate Charge(Event Player, 0);
            Set Player Health(Event Player, Max Health(Event Player));
        End;
''')

# ---------------------------------------------------------------- player hero
# The player was locked to Soldier: 76. Any hero is allowed now (the game's own hero
# select). What the lock also did, putting the trainer's button and movement locks back
# on after a hero change, stays: every (re)spawn re-applies them, and puts you back
# where the run or menu has you standing.
edit('player: any hero',
     '''rule ("Soldier: 76 only") {
    event {
        Ongoing - Each Player;
        All;
        All;
    }
    conditions {
        Is Dummy Bot(Event Player) == False;
    }
    actions {
        Set Player Allowed Heroes(Event Player, Array(Hero(Soldier: 76)));
    }
}

rule ("Soldier: 76 only (anyone who got in as another hero)") {
    event {
        Ongoing - Each Player;
        All;
        All;
    }
    conditions {
        Is Dummy Bot(Event Player) == False;
        Has Spawned(Event Player) == True;
        Hero Of(Event Player) != Hero(Soldier: 76);
    }
    actions {
        Start Forcing Player To Be Hero(Event Player, Hero(Soldier: 76));
        Set Global Variable(locksAt, 0);
    }
}

''',
     '''rule ("Any hero: after picking a hero, the trainer's locks go back on") {
    event {
        Ongoing - Each Player;
        All;
        All;
    }
    conditions {
        Is Dummy Bot(Event Player) == False;
        Has Spawned(Event Player) == True;
    }
    actions {
        Set Global Variable(locksAt, 0);
        If(Compare(Global.state, >=, 2));
            Teleport(Event Player, Global.stand);
        End;
    }
}

''')

# ---------------------------------------------------------------- scoring
# Score = time on target x 391.3 (shots landed x the gun's time between shots, at most
# the time fire was held). Headshots now count twice: every shot that lands a headshot
# adds its time once more (critTime, also capped at the time fire was held). One extra
# per shot, so shotgun pellets don't stack. Missed shots add nothing; they only lower
# the "On target %" accuracy line, which is unchanged. Kill-goal runs (score = time
# left) are unchanged.
NEW_PLAYER_VARS = ['critN', 'critAt']  # appended after the template's last player variable
edit('score: new global for headshot time',
     '        112: goScale\n    player:\n',
     '        112: goScale\n        113: critTime\n    player:\n')
edit('score: headshot counters reset every run',
     '        Set Player Variable(Global.P, gunHits, 0);\n',
     '''        Set Player Variable(Global.P, gunHits, 0);
        Set Player Variable(Global.P, critN, 0);
        Set Player Variable(Global.P, critAt, -1);
''')
edit('score: headshot time reset every run',
     '        Set Global Variable(hitTime, 0);\n',
     '''        Set Global Variable(hitTime, 0);
        Set Global Variable(critTime, 0);
''')
edit('score: headshot time, worked out like hit time',
     '            Set Global Variable(hitTime, Min(Divide(Multiply((Global.P).gunHits, (Global.P).gapSum), (Global.P).gapN), Global.fireTime));\n',
     '''            Set Global Variable(hitTime, Min(Divide(Multiply((Global.P).gunHits, (Global.P).gapSum), (Global.P).gapN), Global.fireTime));
            Set Global Variable(critTime, Min(Divide(Multiply((Global.P).critN, (Global.P).gapSum), (Global.P).gapN), Global.fireTime));
''')
edit('score: count one headshot per shot',
     '    }\n}\n\nrule ("8. Bot dies")',
     # The rule ends inside three open If blocks (the template leaves the closing End;s
     # out at the end of a rule); close them first so this runs for every hit.
     '''                End;
            End;
        End;
        "Headshots count twice: a shot that lands a headshot adds its time once more"
        If(And(Event Was Critical Hit, Compare((Global.P).critAt, !=, (Global.P).gunAt)));
            Set Player Variable(Global.P, critAt, (Global.P).gunAt);
            Modify Player Variable(Global.P, critN, Add, 1);
        End;
    }
}

rule ("8. Bot dies")''')
edit('score: hit time plus headshot time (live score and result)',
     'Multiply(Global.hitTime, 391.3043)',
     'Multiply(Add(Global.hitTime, Global.critTime), 391.3043)',
     2)

# ---------------------------------------------------------------- Baby D.Va countdown
# Getting out of the mech takes longer than the 1 second countdown. Picking Baby D.Va
# switches the countdown to 3 seconds, the 1 second one can't be turned on while she's
# picked, and the run start uses 3 seconds for a new Baby D.Va bot either way.
edit('countdown: picking Baby D.Va switches to 3 seconds',
     '            Set Global Variable(botI, Modulo(Add(Add(Global.botI, Global.step), Count Of(Global.botList)), Count Of(Global.botList)));\n',
     '            Set Global Variable(botI, Modulo(Add(Add(Global.botI, Global.step), Count Of(Global.botList)), Count Of(Global.botList)));\n'
     '            "Baby D.Va needs the 3 second countdown: getting out of the mech takes a moment"\n'
     '            If(Compare(Global.botI, ==, 16));\n'
     '                Set Global Variable(quickStart, False);\n'
     '            End;\n')
edit('countdown: no 1 second countdown with Baby D.Va',
     'Set Global Variable(quickStart, Not(Global.quickStart));',
     'Set Global Variable(quickStart, And(Not(Global.quickStart), Compare(Global.botI, !=, 16)));')
edit('countdown: a new Baby D.Va bot gets 3 seconds',
     'Set Global Variable(startT, Add(Global.now, If-Then-Else(Global.quickStart, 1, 3)));',
     'Set Global Variable(startT, Add(Global.now, If-Then-Else(And(Global.quickStart, Or(Compare(Global.botI, !=, 16), (Global.P).keepBot)), 1, 3)));')

# ---------------------------------------------------------------- Accel option
# New menu option "Accel: KovaaK's / Overwatch" (owAccel). Overwatch: walking bots keep
# KovaaK's top speed (and the Speed % setting) but speed up, slow down and turn with the
# game's own near-instant acceleration instead of KovaaK's. It sits alone in a third
# row under the other options (k = 10, hover 40). "Reset options" turns it off.
edit('accel: new global',
     '        113: critTime\n    player:\n',
     '        113: critTime\n        114: owAccel\n    player:\n')
edit('accel: off at start',
     '        Set Global Variable(sound, True);\n        Set Global Variable(quickStart, False);\n',
     '        Set Global Variable(sound, True);\n        Set Global Variable(quickStart, False);\n        Set Global Variable(owAccel, False);\n')
edit('accel: menu text (11th option)',
     'Custom String("Map outline: {0}", If-Then-Else(Global.outline, Custom String("On"), Custom String("Off"))), Custom String("Reset options")), Evaluate Once(Global.k))',
     'Custom String("Map outline: {0}", If-Then-Else(Global.outline, Custom String("On"), Custom String("Off"))), Custom String("Reset options"), Custom String("Accel: {0}", If-Then-Else(Global.owAccel, Custom String("Overwatch"), Custom String("KovaaK\'s")))), Evaluate Once(Global.k))')
edit('accel: draw 11 options',
     'For Global Variable(k, 0, 10, 1);',
     'For Global Variable(k, 0, 11, 1);')
edit('accel: aim at the third row',
     '            Else If(And(And(Compare(Global.hy, >, -0.2), Compare(Global.hy, <, 1.4)), Compare(Absolute Value(Global.hx), <=, 10.5)));\n'
     '                Set Global Variable(hover, Add(Add(30, If-Then-Else(Compare(Global.hy, >, 0.6), 0, 5)), Round To Integer(Divide(Subtract(8.4, Global.hx), 4.2), To Nearest)));\n'
     '                If(Compare(Global.hover, >, 39));\n',
     '            Else If(And(And(Compare(Global.hy, >, -1), Compare(Global.hy, <, 1.4)), Compare(Absolute Value(Global.hx), <=, 10.5)));\n'
     '                Set Global Variable(hover, Add(Add(30, If-Then-Else(Compare(Global.hy, >, 0.6), 0, If-Then-Else(Compare(Global.hy, >, -0.2), 5, 10))), Round To Integer(Divide(Subtract(8.4, Global.hx), 4.2), To Nearest)));\n'
     '                If(Compare(Global.hover, >, 40));\n')
edit('accel: clicking it toggles it, reset turns it off',
     '            Set Global Variable(outline, Not(Global.outline));\n        Else;\n            Call Subroutine(loadDefs);\n',
     '            Set Global Variable(outline, Not(Global.outline));\n        Else If(Compare(Global.hover, ==, 40));\n            Set Global Variable(owAccel, Not(Global.owAccel));\n        Else;\n            Call Subroutine(loadDefs);\n            Set Global Variable(owAccel, False);\n')
edit('accel: help text',
     'Custom String("Puts every option back to the defaults you picked in the app.")));',
     'Custom String("Puts every option back to the defaults you picked in the app."), Custom String("Overwatch: walking bots keep their speed but speed up, stop and turn as fast as a hero. Best scores only on KovaaK\'s.")));')

# ---------------------------------------------------------------- secondary fire
# Secondary fire was always blocked (Soldier's rockets). With any hero allowed it is
# needed (Widowmaker, Ashe and Ana scope with it): allowed in countdowns and runs, blocked
# in the menu, exactly like primary fire. The menu still reads right click to go back.
edit('fire: secondary like primary',
     '            Allow Button(Global.P, Button(Primary Fire));\n'
     '        Else;\n'
     '            Disallow Button(Global.P, Button(Primary Fire));\n'
     '        End;\n'
     '        Disallow Button(Global.P, Button(Secondary Fire));\n',
     '            Allow Button(Global.P, Button(Primary Fire));\n'
     '            Allow Button(Global.P, Button(Secondary Fire));\n'
     '        Else;\n'
     '            Disallow Button(Global.P, Button(Primary Fire));\n'
     '            Disallow Button(Global.P, Button(Secondary Fire));\n'
     '        End;\n')

# ---------------------------------------------------------------- debug line
# With "Debug line" on (the debug template), a second line shows what the bot really
# does: hero, the scale asked for, its measured height (a ray cast from above, live),
# its actual speed and the speed it should have, and the Size/Speed menu indexes.
edit('debug: bot size and speed line',
     'Custom String("{0}  tick {1}", (Global.b).goPct, Global.dt))))))))), Left, 5, Color(White), Color(White), Color(Gray), Visible To and String, Default Visibility);\n',
     'Custom String("{0}  tick {1}", (Global.b).goPct, Global.dt))))))))), Left, 5, Color(White), Color(White), Color(Gray), Visible To and String, Default Visibility);\n'
     '        Create HUD Text(Global.P, Null, Null, Custom String("bot {0}  scale {1}  tall {2}", Hero Of(First Of(Global.bots)), Global.goScale, Custom String("{0} m\\nspeed {1}  should be {2}", Subtract(Y Component Of(Ray Cast Hit Position(Add(Position Of(First Of(Global.bots)), Vector(0, 6, 0)), Position Of(First Of(Global.bots)), First Of(Global.bots), Null, False)), Y Component Of(Position Of(First Of(Global.bots)))), Horizontal Speed Of(First Of(Global.bots)), Custom String("{0}  size menu {1}  speed menu {2}", If-Then-Else(Compare(Global.speedI, ==, 6), Custom String("hero speed"), Multiply(Multiply(Multiply(Value In Array(Global.bot, 3), Global.pace), (Global.P).mul), Global.unit)), Global.sizeI, Global.speedI))), Left, 6, Color(White), Color(White), Color(Gray), Visible To and String, Default Visibility);\n',
     'debug')

# ---------------------------------------------------------------- apply

for name, old, new, *times in EDITS:
    want = times[0] if times else 1
    if isinstance(want, str):  # 'debug': only in the template that has the debug HUD
        want = 1 if 'v9  time' in t else 0
    n = t.count(old)
    if n != want:
        sys.exit(f'edit "{name}" matched {n} times, expected {want} - nothing written')
    t = t.replace(old, new)

if NEW_PLAYER_VARS:
    import re
    m = re.search(r'    player:\n((?:        \d+: \w+\n)+)', t)
    last = int(m.group(1).strip().split('\n')[-1].split(':')[0])
    add = ''.join(f'        {last + 1 + i}: {v}\n' for i, v in enumerate(NEW_PLAYER_VARS))
    t = t[:m.end()] + add + t[m.end():]

# Every action must sit at the block depth its indentation shows. Rules may end inside
# open If blocks (Overwatch closes them at the end of the rule), so code added at the
# end of a rule could silently land inside one; this catches that.
import re as _re
depth, inact, rname = 0, False, ''
for i, line in enumerate(t.split('\n'), 1):
    s = line.strip()
    if line.startswith('rule ('):
        rname, depth, inact = line, 0, False
        continue
    if s == 'actions {':
        inact, depth = True, 0
        continue
    if inact and line == '    }':
        inact = False
        continue
    if not inact or not s:
        continue
    ind = (len(line) - len(line.lstrip())) // 4 - 2
    if s.startswith('End;'):
        depth -= 1
        expect = depth
    elif s.startswith('Else If(') or s == 'Else;':
        expect = depth - 1
    else:
        expect = depth
    if ind != expect:
        sys.exit(f'line {i} is indented for depth {ind} but sits at depth {expect} in {rname}: {s[:80]}')
    if _re.match(r'(If\(|While\(|For Global Variable\(|For Player Variable\()', s):
        depth += 1

# Parentheses must still balance on every line (outside string literals)
for i, line in enumerate(t.split('\n'), 1):
    s = ''.join(line.split('"')[0::2])
    if s.count('(') != s.count(')'):
        sys.exit(f'unbalanced parentheses on line {i}: {line[:120]}')

open(dst, 'wb').write(t.encode('utf-8'))
print(f'{dst}: {len(EDITS)} edits, {len(t.encode("utf-8"))} bytes')
