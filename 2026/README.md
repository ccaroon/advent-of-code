# Advent Of Code 2026
https://adventofcode.com/2026

Theme: Get the supplies the Elves need by December 12th

Icons: [⭐️🚫]

## Go
* [x] ⭐️⭐️ [Day 01: Dusty Shed](./aoc26/day01)
* [x] ⭐️⭐️ [Day 02: Fulminating Farmland](./aoc26/day02)
* [ ] ⭐️🚫 [Day 03: Foggy Forest](./aoc26/day03)
* [ ] 🚫🚫 [Day 04: Perilous Pier](./aoc26/day04)
* [ ] ⭐️🚫 [Day 05: Rhythmic Factory](./aoc26/day05)
* [ ] ⭐️🚫 [Day 06: Obscured Airfield](./aoc26/day06)
* [ ] ⭐️🚫 [Day 07: Lava Flows](./aoc26/day07)
* [ ] ⭐️🚫 [Day 08: Word Pass](./aoc26/day08)
* [ ] 🚫🚫 [Day 09: Peaceful Parlor](./aoc26/day09)
* [ ] 🚫🚫 [Day 10: Icy Expanse](./aoc26/day10)
* [ ] ⭐️🚫 [Day 11: Sprawling Warehouse](./aoc26/day11)
* [ ] 🚫🚫 [Day 12: Unfathomable Workshop](./aoc26/day12)

Score: 10/24

### Development
Code lives in the `aoc26` go module.

1. ...write code and/or unit tests for example input...
    - If adding a new Day's Puzzle...
        + `cp -a dayTmpl aoc26/day0N`
        + Search & replace all `0X` with `0N`
        + Write puzzle solution code
        + Update unit test cases
        + add a case to the `switch` statement in `main.go`.
2. Run Examples: `mage test <day> <part>`
    - if `<part>` is `0` then run test for both parts
3. Run Solution:
    * `mage run <day> <part>`
    * -OR-
    * `go build .`
    * `./aoc26 <day> <part> <input-file>`
        - `day`: Int representing which Day's Puzzle.
        - `part`: Int representing which Puzzle Part.
        - `input-file`: Full or relative directory to an input file
4. ...repeat...
