# Applies the bot-size fix to a workshop template file (in place copy to out path).
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, 'rb').read().decode('utf-8')

OLD_WALK = '''        "Huge maps: everything is drawn smaller, so the hero is too"
        If(And(Compare(Multiply(Min(Divide(Global.unit, 0.005), 1), Value In Array(Global.pctList, Global.sizeI)), !=, 100), Compare(Value In Array(Global.sc, 2), ==, 1)));
            Start Scaling Player(Event Player, Divide(Multiply(Min(Divide(Global.unit, 0.005), 1), Value In Array(Global.pctList, Global.sizeI)), 100), False);
        End;
'''
NEW_WALK = '''        "Walking bots: as tall as the KovaaK's target, bigger or smaller than the hero. The hero is measured once, at normal size"
        If(Compare(Value In Array(Global.sc, 2), ==, 1));
            If(Compare((Event Player).tall, ==, 0));
                Set Player Variable(Event Player, tall, Subtract(Y Component Of(Ray Cast Hit Position(Add(Position Of(Event Player), Vector(0, 4, 0)), Position Of(Event Player), Event Player, Null, False)), Y Component Of(Position Of(Event Player))));
                If(Or(Compare((Event Player).tall, <, 0.8), Compare((Event Player).tall, >, 3.5)));
                    Set Player Variable(Event Player, tall, 2);
                End;
            End;
            Start Scaling Player(Event Player, Divide(Multiply(2, Add(Global.curR, Global.curH)), (Event Player).tall), False);
        End;
'''
OLD_FLY = '''        "Round targets: as big as in KovaaK's. Others: normal size, shrunk only as much as the whole scene"
        Set Player Variable(Global.b, goSize, If-Then-Else(Compare(Hero Of(Global.b), ==, Hero(Wrecking Ball)), Divide(Multiply(2, Add(Global.curR, Global.curH)), (Global.b).tall), Divide(Multiply(Min(Divide(Global.unit, 0.006), 1), Value In Array(Global.pctList, Global.sizeI)), 100)));
'''
NEW_FLY = '''        "As tall as the KovaaK's target, bigger or smaller than the hero"
        Set Player Variable(Global.b, goSize, Divide(Multiply(2, Add(Global.curR, Global.curH)), (Global.b).tall));
'''
for old, new in [(OLD_WALK, NEW_WALK), (OLD_FLY, NEW_FLY)]:
    n = t.count(old)
    assert n == 1, (n, old[:60])
    t = t.replace(old, new)
open(dst, 'wb').write(t.encode('utf-8'))
print(dst, len(t.encode('utf-8')))
