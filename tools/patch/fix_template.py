# Applies all template changes to an ORIGINAL workshop template.
#   python fix_template.py <original template> <output template>
# Every edit must match exactly once, or the script stops without writing.
import sys

src, dst = sys.argv[1], sys.argv[2]
t = open(src, 'rb').read().decode('utf-8')

EDITS = []
def edit(name, old, new):
    EDITS.append((name, old, new))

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
     'Custom String("Unlocked: walk around inside the area KovaaK\'s gives you. In the air you walk on an invisible floor.")')
# Best scores: only at 100% (index 2), so the Overwatch entries don't count either
edit('scores: size must be 100%',
     'Compare(Value In Array(Global.pctList, Global.sizeI), ==, 100)',
     'Compare(Global.sizeI, ==, 2)')
edit('scores: speed must be 100%',
     'Compare(Value In Array(Global.pctList, Global.speedI), ==, 100)',
     'Compare(Global.speedI, ==, 2)')

# ---------------------------------------------------------------- movement
# Short heroes (Tracer) have low eyes: the scene may now shrink to 60% (was 80%)
# to fit them standing, instead of floating them and locking movement.
edit('movement: stand on the floor for short heroes too',
     'If(Compare(Divide(Subtract(Global.eyeH, 0.15), First Of(Global.sc)), >=, Multiply(Global.unit, 0.8)));',
     'If(Compare(Divide(Subtract(Global.eyeH, 0.15), First Of(Global.sc)), >=, Multiply(Global.unit, 0.6)));')
edit('movement: always an area to walk in, also when floating',
     '''        Set Global Variable(free, And(And(Global.moveOn, Compare(Global.lift, ==, 0)), Compare(Count Of(Value In Array(Global.sc, 11)), >, 0)));
        If(Global.free);
            Set Global Variable(pTmp, Mapped Array(Value In Array(Global.sc, 11), Multiply(Current Array Element, Global.unit)));
''',
     '''        "Where you can walk: the area KovaaK's gives, or else the room's walls, or else the whole scene"
        Set Global Variable(pTmp, If-Then-Else(Compare(Count Of(Value In Array(Global.sc, 11)), >, 0), Value In Array(Global.sc, 11), If-Then-Else(Compare(Count Of(Value In Array(Global.sc, 5)), >, 6), Array(Value In Array(Value In Array(Global.sc, 5), 2), Value In Array(Value In Array(Global.sc, 5), 3), Value In Array(Value In Array(Global.sc, 5), 4), Value In Array(Value In Array(Global.sc, 5), 5), Value In Array(Value In Array(Global.sc, 5), 6), 0), Array(Value In Array(Value In Array(Global.sc, 10), 2), Value In Array(Value In Array(Global.sc, 10), 3), First Of(Value In Array(Global.sc, 10)), Value In Array(Value In Array(Global.sc, 10), 1), 99999, 0))));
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
# Soldier: 76 (the default bot) is 2 m tall in Overwatch (his hurtbox capsule; the
# template's own fallback hero height is 2 m too). He is made exactly as tall as the
# KovaaK's target, 2 x (curR + curH), and every other hero gets the same scale, so
# heroes keep their real size differences:  scale = 2 x (curR + curH) / 2 = curR + curH.
# curR/curH are in metres and already include the scene scale and the Size % setting.
# Size "Overwatch" = the old behaviour: normal size, shrunk only with the whole scene.
edit('size: walking bots',
     '''        "Huge maps: everything is drawn smaller, so the hero is too"
        If(And(Compare(Multiply(Min(Divide(Global.unit, 0.005), 1), Value In Array(Global.pctList, Global.sizeI)), !=, 100), Compare(Value In Array(Global.sc, 2), ==, 1)));
            Start Scaling Player(Event Player, Divide(Multiply(Min(Divide(Global.unit, 0.005), 1), Value In Array(Global.pctList, Global.sizeI)), 100), False);
        End;
''',
     '''        "Walking bots: Soldier (2 m tall) is as tall as the KovaaK's target, other heroes get the same scale. Size Overwatch: normal size"
        If(Compare(Value In Array(Global.sc, 2), ==, 1));
            Start Scaling Player(Event Player, If-Then-Else(Compare(Global.sizeI, ==, 6), Min(Divide(Global.unit, 0.005), 1), Add(Global.curR, Global.curH)), False);
        End;
''')
edit('size: flying bots',
     '''        "Round targets: as big as in KovaaK's. Others: normal size, shrunk only as much as the whole scene"
        Set Player Variable(Global.b, goSize, If-Then-Else(Compare(Hero Of(Global.b), ==, Hero(Wrecking Ball)), Divide(Multiply(2, Add(Global.curR, Global.curH)), (Global.b).tall), Divide(Multiply(Min(Divide(Global.unit, 0.006), 1), Value In Array(Global.pctList, Global.sizeI)), 100)));
''',
     '''        "Wrecking Ball: exactly as big as a round target. Other heroes on round targets: normal size. Tall targets: Soldier (2 m) as tall as the target, others the same scale. Size Overwatch: normal size"
        Set Player Variable(Global.b, goSize, If-Then-Else(And(Compare(Global.sizeI, !=, 6), Compare(Hero Of(Global.b), ==, Hero(Wrecking Ball))), Divide(Multiply(2, Add(Global.curR, Global.curH)), (Global.b).tall), If-Then-Else(Or(Compare(Global.sizeI, ==, 6), Compare(Global.curH, ==, 0)), Divide(Multiply(Min(Divide(Global.unit, 0.006), 1), Value In Array(Global.pctList, Global.sizeI)), 100), Add(Global.curR, Global.curH))));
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
     '''        "Speed Overwatch: the hero walks the way it normally does"
        If(Compare(Global.speedI, ==, 6));
            Set Player Variable(Global.P, walkV, Multiply(Velocity Of(Global.b), Vector(1, 0, 1)));
        End;
        If(And(Not((Global.P).pinned), Compare(Global.speedI, !=, 6)));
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

for name, old, new in EDITS:
    n = t.count(old)
    if n != 1:
        sys.exit(f'edit "{name}" matched {n} times, expected 1 - nothing written')
    t = t.replace(old, new)

# Parentheses must still balance on every line (outside string literals)
for i, line in enumerate(t.split('\n'), 1):
    s = ''.join(line.split('"')[0::2])
    if s.count('(') != s.count(')'):
        sys.exit(f'unbalanced parentheses on line {i}: {line[:120]}')

open(dst, 'wb').write(t.encode('utf-8'))
print(f'{dst}: {len(EDITS)} edits, {len(t.encode("utf-8"))} bytes')
