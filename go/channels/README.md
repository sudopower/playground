# Go channels practice

Practice programs and interview questions on Go channels, started 2026-12-03.

This file is the record of what has been tested and what comes next. It travels with the repo, so the practice can continue on any device. Last updated 2026-12-12.

## What is here

| Folder | What it holds |
|---|---|
| `create-send-read-close/`, `start-1k-print-end/` | The first two exercises. |
| `ping-pong/` | Challenge 1. |
| `buffered-vs-unbuffered/` | `drain-with-done.go` is challenge 3. `main.go` holds predictions and a semaphore limiter, and `read-closed-channel.go` checks `len` and `cap` after a close. |
| `select/` | A `select` exercise. Part 1 (predictions) is written; parts 2, 3 and the bonus are open. |
| `questions/` | The 35 interview questions, each with its program, and `ANSWERS.md`. |

There is no `go.mod`, so run a program by naming its file: `go run ping-pong/main.go`.

## Using the questions

1. Open `questions/qNN.go`. The question is the comment at the top.
2. Predict what the program does before running anything.
3. Run it: `cd questions && go run qNN.go`
4. Compare with [questions/ANSWERS.md](questions/ANSWERS.md).

Things to know:

- Every question file starts with `//go:build ignore`. That lets many `main` programs share one folder without the editor reporting `main redeclared`. `go run qNN.go` works as usual.
- Some programs end with `fatal error: all goroutines are asleep - deadlock!` or a panic. That is the point of those questions. If a program seems to hang, that may be the answer too: stop it with Ctrl-C.
- A file named `qNN-word.go` is a changed version of question NN's program. Its comment says what was changed and why.
- A few programs need an argument. The `Run:` lines in the comment show it.
- Questions 1 to 7 have no program of their own. They are about `ping-pong/main.go` and are written out in [questions/q01-07-ping-pong.md](questions/q01-07-ping-pong.md).
- The programs were written and checked with Go 1.25. `q32-wggo.go` needs 1.25 or newer.

## Progress

| ID | Topic | Status | Answers, newest first |
|---|---|---|---|
| T1 | Unbuffered send and receive block until paired | solid | Q21 correct, Q15a correct, Q14b partial, Q2 correct |
| T2 | Deadlock detection by the runtime | solid | Q14a correct, Q2 correct |
| T3 | `close` and `range` | solid | Q22a correct, Q18 correct, Q17 partial, Q16 wrong, Q6 correct, Q3 correct |
| T4 | Close safety | solid | Q29 correct, Q28 correct, Q27b partial, Q22b correct, Q4 correct |
| T5 | Tracing which goroutine receives which value | solid | Q23 correct, Q13 correct, Q1 partial |
| T6 | Buffered vs unbuffered: storage vs synchronization | solid | Q24 correct, Q7 correct, Q5 wrong |
| T7 | Buffered channel capacity | solid | Q20 correct, Q8 correct |
| T8 | Goroutine scheduling | solid | Q31 correct, Q27a correct, Q26 correct, Q25 partial, Q12 correct, Q11b wrong, Q9 correct |
| T9 | `select` | untested | |
| T10 | Nil channels in `select` | solid | Q30 correct, Q11a correct, Q10 partial |
| T11 | Done channel and cancellation | untested | |
| T12 | Exit races and `sync.WaitGroup` | solid | Q34 correct, Q33 correct, Q32 partial, Q19 correct, Q15b partial |
| T13 | `defer` in goroutines | shaky | Q36 partial, Q35 correct |

### What to remember

- **T1.** A send with no receiver blocks forever. `make(chan int)` is an unbuffered channel, not a nil one. Only a channel that was declared and never made (`var ch chan int`) is nil.
- **T2.** `all goroutines are asleep` only fires when every goroutine is blocked. One goroutine that is still running turns it into a silent hang. The deadlock report is a fatal error, not a panic: `recover` cannot catch it and deferred functions do not run.
- **T3.** `range` ends on close. Closing does not discard buffered values: receives and `range` drain the buffer first, with `ok` true, and only then return the zero value with `ok` false. `ok` means "this value was really sent". It does not mean "the channel is open".
- **T4.** A send on a closed channel panics, and so does a second close. A close is only safe once every sender has finished. A program that exits first can hide the panic.
- **T5.** In ping-pong, player a gets the odd values, and the closing value is `maxTurns + 1`.
- **T6.** An unbuffered send is also a meeting point with the other goroutine. A buffered send is not, so a goroutine can receive its own value. Buffering changes the output only when the code relied on that meeting point.
- **T7.** A buffered send blocks only when the buffer is full. `len` is what is waiting in the buffer and `cap` is its size. An unbuffered channel is `0 0`.
- **T8.** `go f()` only schedules `f`; the caller keeps running. Goroutines do not run in the order they were started. Order only matters when nothing forces a wait, and a blocking channel operation forces the wait. One goroutine's sends arrive in the order it made them; sends from different goroutines have no order between them.
- **T9.** A `select` with no `default` blocks until a case is ready. It does not fall through.
- **T10.** A nil channel disables its `select` case. A closed channel's case is always ready, so a merge loop that does not set it to nil spins at full speed. If every case is disabled and there is no `default`, the `select` blocks forever.
- **T11.** No questions yet. Used correctly in challenge 3, where `close(done)` releases `main`.
- **T12.** `main` returning kills goroutines mid-work. When nothing makes `main` wait, any prefix of the output is possible. `wg.Add` goes before the `go` statement. A WaitGroup is passed by pointer. `wg.Go(f)` (Go 1.25) does the `Add` and `Done` itself. A goroutine should signal that it is done as the very last thing it does.
- **T13.** Deferred calls run in reverse order when the function returns, so `defer close(done)` goes first to run last. They do not run when the process exits or on a fatal error.

## Next up

1. **Challenge 6: fan-in with `select`**: done 2026-12-12 (`select/fan-in.go`), including the 60 ms deadline stretch with `time.After`.
   - Write `producer(name string, n int, delay time.Duration) <-chan string`. It starts a goroutine that sends `n` values, waiting `delay` between sends, and closes the channel when it has finished.
   - Start two producers: 5 values each, one 10 ms apart and one 25 ms apart.
   - `main` merges both with one `select` loop that ends when both channels are closed. No hardcoded count.
   - Before running it, write the order you expect as a comment.
   - It should pass `go vet`, run clean under `go run -race`, and be formatted with `gofmt`.
   - Stretch: an overall 60 ms deadline as a third `select` case.
2. **Its interview.** One more question on `defer` (T13, shaky), then `select` questions (T9, untested) asked on the challenge 6 code. The part 1 predictions in `select/main.go` are reviewed at the same time.
3. **Challenge 7: done channel cancellation** (T11, untested).
4. Challenge 2 is lower priority now that T2 is solid.

Challenge 6 is the same exercise as the bonus in `select/main.go`, and challenge 7 is its part 3. Each only needs doing once.

## Challenges

| # | Challenge | Status | File |
|---|---|---|---|
| 0a | Create, send, read, close | done | `create-send-read-close/main.go` |
| 0b | 1000 goroutines send their ID | done | `start-1k-print-end/main.go` |
| 1 | Ping-pong | done | `ping-pong/main.go` |
| 2 | Deadlock hunt | not started | |
| 3 | Buffered vs unbuffered | done | `buffered-vs-unbuffered/drain-with-done.go` |
| 4 | Range and close | not started | |
| 5 | Comma-ok | not started | |
| 6 | Fan-in with `select` | done | `select/fan-in.go` |
| 7 | Done channel cancellation | not started | |
| 8 | Worker pool | not started | |
| 9 | Pipeline | not started | |
| 10 | Buffered forwarder with the nil trick | not started | |
| 11 | Rate limiter | not started | |

Not reviewed in the interview loop yet: `buffered-vs-unbuffered/main.go`, `buffered-vs-unbuffered/read-closed-channel.go` and `select/main.go`.

## Question index

The last column is filled in only where the answer was off. It holds the point to take away.

| Q | Topic | Program | Question | Result | Point to take away |
|---|---|---|---|---|---|
| Q1 | T5 | [q01-07](questions/q01-07-ping-pong.md) | How many values pass, and who closes, with `maxTurns = 4`? | partial | Who closes depends on `maxTurns`: a closes when it is even, b when it is odd. |
| Q2 | T1, T2 | [q01-07](questions/q01-07-ping-pong.md) | Swap the serve and `go player(...)` in the unbuffered program? | correct | |
| Q3 | T3 | [q01-07](questions/q01-07-ping-pong.md) | What is b doing at `close`, and how does the program exit? | correct | |
| Q4 | T4 | [q01-07](questions/q01-07-ping-pong.md) | Why can `close` and the send never collide? | correct | |
| Q5 | T6 | [q01-07](questions/q01-07-ping-pong.md) | Change `table` to `make(chan int, 1)`. What changes? | wrong | Turns stay in order, but the players stop alternating: a player can take back its own value. |
| Q6 | T3 | [q01-07](questions/q01-07-ping-pong.md) | Remove the close and the turn limit. What happens? | correct | |
| Q7 | T6 | [q01-07](questions/q01-07-ping-pong.md) | Buffered version with the serve before `go player(...)`? | correct | |
| Q8 | T7 | [q08.go](questions/q08.go) | Capacity 2, three sends, no receiver: what prints, how does it end? | correct | |
| Q9 | T8 | [q09.go](questions/q09.go) | `main` contains only `go fmt.Println("hello")`: what prints? | correct | |
| Q10 | T10 | [q10a.go](questions/q10a.go), [q10b.go](questions/q10b.go) | `select` on a nil channel, with and without `default`: what happens? | partial | Without `default` a `select` blocks. With only a nil channel it blocks forever, which ends in the deadlock error. |
| Q11a | T10 | [q11.go](questions/q11.go) | `select` over a nil channel and a live one with a sender: what prints? | correct | |
| Q11b | T8 | [q11.go](questions/q11.go) | Same program: is the output guaranteed? | wrong | Yes. The `select` blocks until b is ready, so either order of the goroutines gives `b 7`. |
| Q12 | T8 | [q12a.go](questions/q12a.go), [q12b.go](questions/q12b.go) | Two programs: which output is guaranteed and which depends on scheduling? | correct | |
| Q13 | T5 | [q13.go](questions/q13.go), [q13-closer.go](questions/q13-closer.go) | Ping-pong with `maxTurns = 5`: values passed, who prints turn 5, who closes? | correct | |
| Q14a | T2 | [q14.go](questions/q14.go) | Blocked send in `main` while another goroutine sleeps in a loop: what happens? | correct | |
| Q14b | T1 | [q14.go](questions/q14.go) | Same program: why does the send block? | partial | `make(chan int)` is an unbuffered channel, not a nil one. The send blocks because nobody receives. |
| Q15a | T1 | [q15a.go](questions/q15a.go) | Challenge 3 code with `close(done)` replaced by `done <- 1`: does it still work? | correct | |
| Q15b | T12 | [q15b.go](questions/q15b.go) | Also remove `main`'s `<-done`: what can it print? | partial | Any prefix of the four lines is possible, but all four is by far the most common. |
| Q16 | T3 | [q16.go](questions/q16.go) | Buffered channel filled, closed, ranged over, then one more receive: what prints? | wrong | Closing does not discard buffered values. `range` still delivers them, and only then does a receive give `0 false`. |
| Q17 | T3 | [q17.go](questions/q17.go) | Buffer holding one value, closed, then two comma-ok receives: what prints? | partial | `ok` means "this value was really sent", not "the channel is open". |
| Q18 | T3 | [q18.go](questions/q18.go) | Two real zeros buffered, closed, three comma-ok receives: what prints? | correct | |
| Q19 | T12 | [q19.go](questions/q19.go) | `wg.Add(1)` inside each goroutine: what can it print, what is the bug, how to fix it? | correct | |
| Q20 | T7 | [q20.go](questions/q20.go) | `len` and `cap` at six points, including after close and for an unbuffered channel. | correct | |
| Q21 | T1 | [q21.go](questions/q21.go) | Nil channel vs unbuffered channel: `== nil`, a paired send and receive, then `close` on each. | correct | |
| Q22a | T3 | [q22.go](questions/q22.go) | Closed buffered channel: two comma-ok receives, then `range` over it. | correct | |
| Q22b | T4 | [q22.go](questions/q22.go) | Same program: a send after the close. | correct | |
| Q23 | T5 | [q23.go](questions/q23.go) | Three-goroutine pipeline over two unbuffered channels: output, guarantee, order of closes. | correct | |
| Q24 | T6 | [q24.go](questions/q24.go) | Same pipeline with both channels buffered: what changes? | correct | |
| Q25 | T8 | [q25.go](questions/q25.go) | Three `go fmt.Println(i)` then a 100 ms sleep: what prints, what is guaranteed? | partial | Nothing is guaranteed here, least of all the order. Goroutines do not run in the order they were started. |
| Q26 | T8 | [q26.go](questions/q26.go) | Three goroutines send on one unbuffered channel, `main` receives three times: what is guaranteed? | correct | |
| Q27a | T8 | [q27.go](questions/q27.go) | `main` closes the channel straight after starting the senders: most likely outcome? | correct | |
| Q27b | T4 | [q27.go](questions/q27.go), [q27-sleep.go](questions/q27-sleep.go) | Same program: what other outcome is possible? | partial | A goroutine that sends after the close panics. `main` exiting first only hides it. |
| Q28 | T4 | [q28.go](questions/q28.go), [q28-a.go](questions/q28-a.go), [q28-b.go](questions/q28-b.go) | Three producers, one channel, a closer goroutine with a WaitGroup; then two broken variants. | correct | |
| Q29 | T4 | [q29.go](questions/q29.go) | Fill in the 3 x 3 table: send, receive, close on a nil, an open and a closed channel. | correct | |
| Q30 | T10 | [q30.go](questions/q30.go), [q30-counter.go](questions/q30-counter.go) | Merge loop that sets each channel to nil when closed: what prints, and what happens without `a = nil`? | correct | |
| Q31 | T8 | [q31.go](questions/q31.go) | Two goroutines send on one channel: which of five orders are possible? | correct | |
| Q32 | T12 | [q32.go](questions/q32.go), [q32-wggo.go](questions/q32-wggo.go) | `sync.WaitGroup` passed by value: what prints, how does it end, what is the bug and the fix? | partial | The three `worker` lines always print and `all done` never does: `Wait` deadlocks on the copied WaitGroup. |
| Q33 | T12 | [q33.go](questions/q33.go), [q33-recover.go](questions/q33-recover.go) | `wg.Add(2)` but only one `Done`: which lines print, and how does it end? | correct | |
| Q34 | T12 | [q34.go](questions/q34.go), [q34-slow.go](questions/q34-slow.go) | Goroutine closes `done` in the middle of its work, with a deferred print: which lines are guaranteed? | correct | |
| Q35 | T13 | [q35.go](questions/q35.go), [q35-swapped.go](questions/q35-swapped.go) | Three defers, the first being `defer close(done)`: what prints, in what order? Then swap the first two. | correct | |
| Q36 | T13 | [q36.go](questions/q36.go) | Goroutines with `defer wg.Done()` and `defer fmt.Println("deferred", i)`, then `i *= 10`: what prints, what is guaranteed? | partial | (to fill in once the reason for the `deferred` values is worked out) |

## How this record is kept

These rules keep the statuses above deterministic. Whoever continues the interview follows them.

1. Every interview question gets one row in the question index, with a result of `correct`, `partial`, `wrong` or `open` (asked, not yet answered), and a file in `questions/` if it has a program.
2. Every row belongs to one topic. If one answer is right on one topic and wrong on another, it is split into two rows (`Q11a`, `Q11b`).
3. A topic's status is computed only from its answers, newest first:
   - `untested`: no answers.
   - `weak`: the newest answer is `wrong`.
   - `shaky`: the newest answer is `partial`; or it is `correct` but the one before it is `wrong` or `partial`; or it is `correct` and it is the only answer.
   - `solid`: the two newest answers are both `correct`, whatever came before them.
4. **Next up** is ordered: `weak` topics first, then `shaky`, then `untested`, then the next unfinished challenge.
5. A challenge is `done` only after the code has been read and run, under `-race` where goroutines are involved.
6. Rows are not deleted. A correction is a new row.
7. A challenge can be started at any point. The queue then resumes in that challenge's interview, using its code where possible.
8. An answer that hints at a gap on another topic, without being clear enough to grade, is probed with the very next question.
9. One question at a time. Every program is run to get the real answer before an answer is graded.

## Parked for later

- **Instrumenting a program to observe it:** a loop counter, `sync/atomic` for a counter shared between goroutines, and a `time.AfterFunc` watchdog that stops a program that would otherwise never end. `questions/q30-counter.go` is a worked example. Explained once, not practised yet.
