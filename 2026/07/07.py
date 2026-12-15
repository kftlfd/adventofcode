import re
import sys
import time
from typing import NamedTuple

import z3  # install z3-solver


class Point(NamedTuple):
    x: int
    y: int


class LineAt(NamedTuple):
    id: str
    x: int
    y: int


class LineFrom(NamedTuple):
    id: str
    x: int
    y: int
    from_id: str


class LineBetween(NamedTuple):
    id: str
    left: str
    right: str


def main():
    start = time.perf_counter()

    targets = sys.argv[1:]
    if not targets:
        print("Usage: 07.py SHOVEL X < input.txt")
        return
    print("looking for:", ", ".join(targets))

    solver = z3.Solver()
    vars = {}

    def get_point(label: str) -> Point:
        x, y = label + "_x", label + "_y"
        if x not in vars:
            vars[x] = z3.Real(x)
        if y not in vars:
            vars[y] = z3.Real(y)
        return Point(x=vars[x], y=vars[y])

    at_line = re.compile(r"^(\w+) is at (\d+),(\d+)$")
    from_line = re.compile(r"^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$")
    between_line = re.compile(r"^(\w+) is between (\w+) and (\w+)$")

    for line in sys.stdin:
        line = line.rstrip("\n")

        if match := at_line.match(line):
            g = match.groups()
            instr = LineAt(id=str(g[0]), x=int(g[1]), y=int(g[2]))
            p = get_point(instr.id)
            solver.add(p.x == instr.x)
            solver.add(p.y == instr.y)

        elif match := from_line.match(line):
            g = match.groups()
            instr = LineFrom(id=str(g[0]), x=int(g[1]), y=int(g[2]), from_id=str(g[3]))
            p = get_point(instr.id)
            from_p = get_point(instr.from_id)
            solver.add(p.x == from_p.x + instr.x)
            solver.add(p.y == from_p.y + instr.y)

        elif match := between_line.match(line):
            g = match.groups()
            instr = LineBetween(id=str(g[0]), left=str(g[1]), right=str(g[2]))
            p = get_point(instr.id)
            left_p = get_point(instr.left)
            right_p = get_point(instr.right)
            solver.add(p.x == (left_p.x + right_p.x) / 2)
            solver.add(p.y == (left_p.y + right_p.y) / 2)

        else:
            raise ValueError(f"unrecognized input line: `{line}`")

    if solver.check() == z3.sat:
        m = solver.model()
        for target in targets:
            p = get_point(target)
            print(f"{target} -> {m.eval(p.x)},{m.eval(p.y)}")
    else:
        print("solver failed")

    print(f"time: {((time.perf_counter() - start) * 1_000):.3f}ms")


if __name__ == "__main__":
    main()
