# debounce

A tiny, dependency-free Go package for coalescing rapid, repeated calls into
a single delayed call.

Each call to `After` cancels and reschedules any call still pending from an
earlier one, so your function only actually runs once no call has come in
for the given delay — the same idea as debounce in JavaScript, applied to a
plain Go function.

## Install

```sh
go get github.com/ryanjohnsontv/debounce
```

## Usage

```go
package main

import (
 "fmt"
 "time"

 "github.com/ryanjohnsontv/debounce"
)

func main() {
 var d debounce.Debouncer

 for i := range 5 {
  d.After(200*time.Millisecond, func() {
   fmt.Println("settled at", i)
  })
  time.Sleep(50 * time.Millisecond) // faster than the delay, so each call reschedules
 }

 time.Sleep(300 * time.Millisecond)
 // Output: settled at 4
}
```

Only the last call in a rapid burst ever actually runs.

## Canceling a pending call

`Cancel` drops a still-pending call so it never runs, if one is currently
scheduled:

```go
var d debounce.Debouncer

d.After(time.Second, doSomething)
d.Cancel() // doSomething never runs
```

It reports whether it actually canceled something — `false` if nothing was
pending, or if the pending call had already started running by the time
`Cancel` was called. `Cancel` can't stop a call once it's running, only one
still waiting out its delay.

## Checking what's pending

`Pending` reports whether a call is currently scheduled and hasn't fired
yet:

```go
d.After(time.Second, doSomething)
d.Pending() // true

time.Sleep(2 * time.Second)
d.Pending() // false — it already ran
```

## Clean shutdown

`Stop` cancels a pending call so it never runs, _and_ blocks until a call
that's already running finishes — so by the time `Stop` returns, nothing
is pending or still in flight:

```go
var d debounce.Debouncer
d.After(time.Second, doSomething)

// ... later, e.g. during shutdown:
d.Stop() // waits for doSomething to finish if it's already running
```

Prefer `Stop` over `Cancel` whenever you need the guarantee that nothing
from this `Debouncer` is still running by the time you move on — such as
right before your program exits.

## Notes

- The zero value of `Debouncer` is ready to use — no constructor needed.
- Safe for concurrent use from multiple goroutines.
- `fn` runs on its own goroutine (via `time.AfterFunc`); a panic inside it
  is recovered and dropped rather than crashing the process.
- One `Debouncer` holds exactly one pending call at a time. Use a separate
  `Debouncer` per independent thing you want debounced.
