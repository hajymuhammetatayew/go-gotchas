# Go Gotchas

A short, hands-on course covering subtle Go bugs and how to avoid them.

## Map of Common Go Gotchas

```mermaid
flowchart TD
    G["Go Gotchas"] --> S["Slices & Memory"]
    G --> C["Concurrency"]
    G --> T["Types & Interfaces"]
    G --> L["Loops & Defer"]
    G --> M["Maps & Pointers"]

    S --> S1["Append Aliasing"]
    S --> S2["Sub-slice Memory Leak"]

    C --> C1["Goroutine Leaks"]
    C --> C2["Data Races"]
    C --> C3["Channel Deadlocks"]

    T --> T1["Typed-nil Interface != nil"]
    T --> T2["Value vs Pointer Receiver"]

    L --> L1["Defer in Loops"]
    L --> L2["Defer Arg Evaluation"]

    M --> M1["Nil Map Write Panic"]
    M --> M2["Non-addressable Map Values"]
```

## Lessons

| # | Topic | Status |
|---|-------|--------|
| 01 | [Append Aliasing](01-append-aliasing/Readme.md) | Ready |
| 02 | [Sub-slice Memory Leak](02-sub-slice-memory-leak/Readme.md) | Ready |
| 03 | [Goroutine Leaks](03-goroutine-leaks/Readme.md) | Ready |
| 04 | [Data Races](04-data-races/Readme.md) | Ready |
| 05 | [Channel Deadlocks](05-channel-deadlocks/Readme.md) | Ready |
| 06 | [Typed-nil Interface != nil](06-typed-nil-interface/Readme.md) | Ready |
| 07 | [Value vs Pointer Receiver](07-value-vs-pointer-receiver/Readme.md) | Ready |
| 08 | [Defer in Loops](08-defer-in-loops/Readme.md) | Ready |

## How to Use

Each lesson contains:
- `Readme.md` — concise explanation and common pitfalls
- `exercise/` — buggy code + failing test
- `solution/` — fixed code + passing test

Run a lesson's tests:

```bash
go test -v ./01-append-aliasing/exercise
go test -v ./01-append-aliasing/solution
```
