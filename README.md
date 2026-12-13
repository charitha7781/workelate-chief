# Chief (WorkElate 5pm Decision)

Chief is an AI assistant for the WorkElate problem The 5pm Decision. At a chosen clock time it answers Leena Das using only records dated at or before that time: whether the 12 Pune night-shift buses are reserved, the real price increase, and who must do what before the 5 pm cut-off.

It never sends anything. Every reminder and supplier draft is prepared for human review.

## Layout

- cmd/chief: command-line entry point
- internal/: one package per step (asof, access, agreement, price, approval, followup, next)
- docs/PLAN.md: architecture, rules, pilot reading and build order

## Build

Go 1.24 or later, standard library only. Run: go run ./cmd/chief

The official checker check.py (Python 3.9+) grades the output files. It is not in this repository yet.

## Status

See docs/PLAN.md.
