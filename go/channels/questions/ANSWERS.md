# Answers

Predict first, then look. Every answer here was checked by running the program. The `Checked:` line under each answer gives the numbers from those runs, so you can repeat them.

Questions 1 to 7 are about `../ping-pong/main.go` and are written out in [q01-07-ping-pong.md](q01-07-ping-pong.md). Every other question is the comment at the top of its `qNN.go` file.

## Q1

5 values travel through `table`. Turns 1 to 4 are printed, and a fifth value (5) is sent but never printed. It exists only to trigger the close.

Player a calls `close(table)`. Player a receives the serve, so a gets every odd value: 1, 3, 5. The closing value is `maxTurns + 1 = 5`, which is odd. The rule is about `maxTurns`: when `maxTurns` is odd the closing value is even and lands on b.

Checked: `ping-pong/main.go` with `maxTurns = 4` printed turns 1 to 4 in order (a, b, a, b) and exited 0 in 20 of 20 runs under `-race`. A copy with a print before the close showed `closed by a on value 5` in 50 of 50 runs.

## Q2

It prints nothing and stops with `fatal error: all goroutines are asleep - deadlock!` and exit status 2. The send `table <- 1` on an unbuffered channel blocks until a receiver takes the value, and the goroutine that would receive is only started on the next line, which is never reached. `main` is then the only goroutine and it is blocked, so the runtime sees that nothing can ever run and aborts. With an unrelated goroutine still running, you would get a silent hang instead of that error.

Checked: `ping-pong/main.go` with `maxTurns = 4` and the two lines swapped ended with the deadlock error, showing `goroutine 1 [chan send]`, and exit status 2.

## Q3

Player b is in its `range` loop, either already blocked in the receive or on its way to it. Its send of 5 completed the instant a received it, and a then needs a moment to check the condition and close.

From the close to the exit: the close ends b's `range` loop, so `player("b", table)` returns, so `main` returns, and that ends the program. Both orders give the same result, because a receive on a closed channel returns immediately.

Checked: `ping-pong/main.go` with `maxTurns = 4` exited 0 in 20 of 20 runs under `-race`. The rest is a trace of the code, not something a run shows.

## Q4

There is only ever one value in play, and only the goroutine holding it can act. The other one is blocked in a receive. The closing player does not pass the value on, so the other player never receives another value, never gets past the `range` line, and can never reach the send `table <- turn + 1`. Its loop just ends when the close arrives.

Checked: `ping-pong/main.go` with `maxTurns = 4` printed turns 1 to 4 and exited 0 in 20 of 20 runs under `-race`, so no send ever hit the closed channel.

## Q5

Turns 1 to 4 still print in order, once each, and the program exits 0. There is still only one value in play, so the turn sequence cannot break.

What changes is who takes each turn: the players stop alternating. With a buffer, a send no longer waits for the other goroutine to receive. The value sits in the buffer, and the sender loops straight back to its own receive and can take its own value back. Player b usually takes turn 1, because `main` serves into the buffer without blocking, then calls `player("b", table)` and reads its own serve before goroutine a has started running.

So the unbuffered channel was doing two jobs: carrying the value, and forcing the players to alternate. The buffer keeps the first job and drops the second.

Checked: 200 runs of `ping-pong/main.go` with `maxTurns = 4` and the buffered channel gave b, a, b, a 180 times, b, b, a, b 15 times, b, b, b, b 3 times and b, b, b, a 2 times. The mix depends on the machine and its load (a later batch of 200 gave b, b, b, b 153 times), but b took turn 1 in every run. The unbuffered program always gives a, b, a, b.

## Q6

It keeps going forever. The two players pass the value back and forth, printing an ever-increasing turn number.

- No deadlock: there is always one goroutine able to make progress, so the runtime never sees all goroutines asleep.
- No panic: nothing closes the channel, so no send can hit a closed one.
- No exit: `main` is itself one of the players, stuck in its `range` loop, so it never returns. You stop it with Ctrl+C.

Checked: `ping-pong/main.go` with the `if` block deleted was still printing when it was killed after 3 seconds. It had printed 682758 turns, in order and strictly alternating a, b, with no error.

## Q7

No deadlock. The buffered send stores the 1 without needing a receiver, so `main` goes on to start goroutine a and then calls `player("b", table)`. Turns 1 to 4 print in order and the program exits 0.

Which player receives the serve is not guaranteed, but in practice it is b. `go player("a", table)` only schedules a. It does not make a run first. `main` keeps running and reaches its own receive in `player("b", table)` before a has started. As in Q5, the players do not have to alternate after that.

Checked: 200 runs of `ping-pong/main.go` with `maxTurns = 4`, the buffered channel and the two lines swapped all printed turns 1 to 4 in order and exited 0. b took turn 1 in every run (b, b, b, b 158 times, b, a, b, a 22, b, b, b, a 12, b, b, a, b 8).

## Q8

It prints `A`, then stops with `fatal error: all goroutines are asleep - deadlock!` and exit status 2. `B` never prints. The buffer holds two values, so the first two sends return at once. The third send blocks, because the buffer is full and nothing receives from the channel. `main` is the only goroutine, so the runtime aborts.

Checked: `go run q08.go` printed `A`, then the deadlock error with `goroutine 1 [chan send]`, and exit status 2.

## Q9

Most likely it prints nothing. `go` only queues the goroutine, and `main` carries on without waiting. `main` then returns, which ends the process, and the goroutine almost never gets scheduled before that. `hello` is possible in rare cases: printing nothing is a tendency and not a guarantee, because nothing makes `main` wait.

Checked: `q09.go` printed nothing in 300 of 300 runs.

## Q10

1. It prints `nothing`. A nil channel case can never be ready, so the `select` takes `default`.
2. It stops with `fatal error: all goroutines are asleep - deadlock!` and exit status 2. A `select` with no `default` does not fall through when nothing is ready. It blocks until some case becomes ready. The only case is a nil channel, which is never ready, so `main` blocks forever, and the runtime aborts because no other goroutine exists. So `default` is what makes a `select` non-blocking.

Checked: `q10a.go` printed `nothing` and exited 0. `q10b.go` ended with the deadlock error, showing `goroutine 1 [chan receive (nil chan)]`, and exit status 2.

## Q11

It prints `b 7`, and it always does: the output is guaranteed. Case a never fires, because a nil channel is never ready. The `select` has no `default`, so it waits for case b, and `main` cannot exit until the `select` finishes. Both possible orders give the same result:

- `main` gets to the `select` first: nothing is ready, so the `select` blocks. When the goroutine sends 7, case b becomes ready and runs.
- The goroutine gets to its send first: the send blocks, because `b` is unbuffered and nobody is receiving yet. When `main` reaches the `select`, case b is ready immediately.

Scheduling order only decides the outcome when nothing forces a wait. A blocking channel operation is exactly what forces one.

Checked: `q11.go` printed `b 7` in 100 of 100 runs.

## Q12

- Program A prints `1`, guaranteed. The receive blocks `main` until the goroutine sends, so scheduling cannot change it.
- Program B prints `0` in practice, but `1` is possible. Nothing makes `main` wait, so it depends on whether the goroutine manages to send before `main` reads `len(ch)`. With one core (`GOMAXPROCS=1`), `0` is near-certain but still not promised by the language.

Checked: 300 runs each. `q12a.go` printed `1` every time. `q12b.go` printed `0` every time, and again in 300 runs with `GOMAXPROCS=1`.

## Q13

1. 6 values. Turns 1 to 5 are printed, and a sixth value (6) is sent but never printed. It only triggers the close.
2. Player a prints turn 5. Player a receives the serve, so a gets every odd value.
3. Player b (the `main` goroutine) calls `close(table)`, on value 6, which is `maxTurns + 1`.

Checked: `q13.go` printed turns 1 to 5 as a, b, a, b, a and exited 0 in 20 of 20 runs. `q13-closer.go` prints the same five lines and then `closed by b on value 6`.

## Q14

Nothing is printed, and the program hangs with no error until you press Ctrl+C. `main` is stuck on the send `ch <- 1`, so `sent` never prints. `ch` is a real unbuffered channel, not a nil one (`make(chan int)` creates it), and the send blocks because no goroutine ever receives from it.

There is no deadlock error because the looping goroutine keeps waking up on its timer, so the runtime never sees every goroutine asleep. That goroutine only hides the problem. It does not cause it.

Checked: `q14.go` was still running with no output after 2 minutes. It never ends on its own, so stop it with Ctrl+C.

## Q15

1. Yes. It still prints `val:  1` to `val:  4` and exits cleanly. `done <- 1` is a send on an unbuffered channel, and the `<-done` in `main` is the matching receive. The one difference: `close(done)` needs nobody listening, while `done <- 1` needs exactly one receiver, or the goroutine blocks.
2. Any prefix of the four lines, in order: all four, the first three, two, one, or nothing. Nothing makes `main` wait any more. As soon as the goroutine takes the first value, the 4th send unblocks, `main` closes `ch` and returns, and the program ends wherever the goroutine has got to. All four is by far the most common, because the goroutine is already running while `main` has to be woken up first.

Checked: `q15a.go` printed all four lines and exited cleanly in 300 of 300 runs. In 300 runs, `q15b.go` printed all four 272 times, `1 2 3` 10 times, only `1` 10 times, `1 2` 5 times and nothing 3 times.

## Q16

It prints `1`, `2`, `3`, then `0 false`. Closing does not throw away buffered values: `range` still delivers all three, in order, and only then ends. The last receive is on a closed, empty channel, so it returns the zero value `0` with `ok` set to `false`.

Checked: `q16.go` printed these four lines in 50 of 50 runs.

## Q17

It prints `5 true`, then `0 false`. `ok` does not mean "the channel is still open". It means "this value was really sent". The 5 was sent before the close, so it comes with `true`. The second receive finds the channel closed and empty, so it gets a made-up zero with `false`.

Checked: `q17.go` printed exactly these two lines when run.

## Q18

It prints `0 true`, `0 true`, `0 false`. The first two zeros are real sent values, so they come with `true`. The third receive finds the channel closed and empty, so its zero is made up and comes with `false`. That is why `ok` exists: the value alone cannot tell a sent 0 from an invented one.

Checked: `q18.go` printed exactly these three lines when run.

## Q19

1. Most likely only `all done`.
2. `wg.Add(1)` runs inside the goroutine, so it races with `wg.Wait()`. When `main` reaches `Wait`, no goroutine has run `Add` yet, so the counter is still 0 and `Wait` returns at once.
3. Move `wg.Add(1)` out of the goroutine, onto the line before the `go` statement.

`go vet q19.go` catches this bug. It reports `WaitGroup.Add called from inside new goroutine`.

Checked: in 300 runs of `q19.go`, 272 printed only `all done`. The rest were a mix, including a few where all three `worker` lines printed.

## Q20

`A: 0 3`, `B: 2 3`, `C: 1 3`, `D: 1 3`, `E: 0 3`, `F: 0 0`. `len` is the number of values waiting in the buffer, and `cap` is the size of the buffer.

- D is still `1 3` because closing leaves the buffered value in place.
- Before E, the first `<-ch` takes that value. The second finds the channel closed and empty, so it returns a zero at once and does not block.
- F is `0 0` because an unbuffered channel has no buffer at all.

Checked: `q20.go` printed exactly these six lines when run.

## Q21

It prints `true false`, then `1`, then panics with `close of nil channel`. `end` never prints, and the exit status is 2. `a` was only declared, so it is nil. `b` was made, so it is a real unbuffered channel: the goroutine's send pairs with the receive in `main`, and `close(b)` is fine. Closing a nil channel always panics.

Checked: `q21.go` printed `true false`, `1`, then `panic: close of nil channel` when run, with exit status 2.

## Q22

It prints `1 true`, `0 false`, `after range`, then panics with `send on closed channel`. `end` never prints, and the exit status is 2.

- `1 true`: the 1 was sent before the close, so it is a real value.
- `0 false`: the channel is now closed and empty.
- No `range` lines: a `range` over a closed, empty channel runs zero times and does not block.
- The panic: a send on a closed channel always panics.

Checked: `q22.go` printed those three lines, then `panic: send on closed channel`, when run, with exit status 2.

## Q23

1. `12`, from 2 + 4 + 6.
2. It is guaranteed. The `range` in `main` cannot end until `out` is closed, and `out` is closed only after the middle goroutine has forwarded every value.
3. `in` is closed first, by the goroutine that sends 1 to 3. That ends the `range` in the middle goroutine. The middle goroutine then closes `out`, which ends the `range` in `main`, and the sum prints.

Checked: `q23.go` printed `12` in 100 of 100 runs under `-race`.

## Q24

1. Yes. It still prints `12`, and that is still guaranteed.
2. Each channel here has one sender and one receiver, so values flow one way, in order, with or without a buffer. In ping-pong both goroutines sent and received on the same channel, so a buffer let a player take back its own value. Buffering changes the result only when the code relied on the send as a meeting point between two goroutines. Otherwise it only changes timing.
3. Senders no longer wait for receivers. The sending goroutine can run its whole loop and close `in` before anyone has received a value. The program probably finishes sooner too, but that is not something to rely on.

Checked: `q24.go` printed `12` in 100 of 100 runs under `-race`.

## Q25

1. `0`, `1` and `2`, one per line, in an order that changes from run to run.
2. The language guarantees nothing here, not even that `0` prints. In practice all three always print, because 100 ms is far longer than they need. What varies is the order: each `go` statement only queues a goroutine, and nothing connects the three, so they can run in any order. Go tends to run the most recently started goroutine first.
3. No. The sleep is a guess about how long the work takes. A `sync.WaitGroup` waits for exactly as long as the goroutines need.

Checked: `q25.go` printed all three numbers in 200 of 200 runs, but as `0 1 2` in only 18. The most common orders were `2 0 1` (53) and `0 2 1` (51).

## Q26

1. `0`, `1` and `2`, one per line, in an order that varies. `2 0 1` is the most common.
2. Guaranteed: all three values print. `main` receives exactly three times and there are exactly three senders, and each receive blocks until a sender arrives, so `main` cannot exit early. Not guaranteed: the order, because the three senders are independent goroutines.

Checked: `q26.go`, 300 runs: `2 0 1` 222 times, `2 1 0` 68, `0 2 1` 6 and `0 1 2` 4.

## Q27

1. Nothing is printed and the program exits cleanly. `main` closes the channel before any goroutine has run, so the `range` ends at once.
2. Two other outcomes are possible. A goroutine could get its send in before the close, and then that value prints. The dangerous one is that every goroutine that sends after the close panics with `send on closed channel`. The panic stays hidden only because `main` exits before the goroutines get to run. It would surface as soon as `main` did anything else after the loop.

Checked: `q27.go` printed nothing and exited cleanly in 500 of 500 runs. `q27-sleep.go` adds a 10 ms sleep at the end of `main` and crashes with `panic: send on closed channel` (exit status 2).

## Q28

1. `6`. Three producers send two values each, and the closer goroutine closes the channel only after `wg.Wait()` says all of them have finished. `main` stays free to receive in the meantime.
2. Variant A panics with `send on closed channel`: the first producer to finish closes the channel while the others still have values to send. A producer that gets as far as its own `close` panics with `close of closed channel`. `main`'s loop ends at the first close, so the count is too low, and `main` can even exit before the panic shows. With several senders, no single sender can safely close.
3. Variant B ends with the deadlock error. The channel is unbuffered and `main` is not receiving yet, so every producer blocks on its first send. No producer reaches `wg.Done()`, so `wg.Wait()` never returns.

Checked: `q28.go` printed `6`. `q28-a.go`, 100 runs: 79 ended in a panic (exit status 2), usually after printing `2`, and 6 of those included `close of closed channel`; the other 21 printed `2` and exited cleanly with the panic hidden. `q28-b.go` ended with `fatal error: all goroutines are asleep - deadlock!` (exit status 2).

## Q29

| Operation | Nil channel | Open channel, nobody on the other side | Closed channel |
|---|---|---|---|
| Send | Blocks forever | Blocks until a receiver arrives | Panics |
| Receive | Blocks forever | Blocks until a sender arrives | Returns the zero value and `false`, immediately |
| Close | Panics | Succeeds | Panics |

Nobody sent the zero value that a closed channel returns. Go makes it up, and the `false` is how you know.

Checked: `go run q29.go nilsend` blocks forever, which the runtime reports as a deadlock with `chan send (nil chan)`. `go run q29.go doubleclose` panics with `close of closed channel`. Both exit with status 2.

## Q30

1. `a 1`, `b 2`, `b 3`, then `done`. Guaranteed: `b 2` comes before `b 3`, because one goroutine sends both and its second send cannot start until the first has been received, and `done` comes last. Not guaranteed: where `a 1` lands among the `b` lines, because the two senders are independent.
2. Each channel's case sees `ok == false` once, when that channel is closed, and sets its variable to nil. The loop condition fails once both are nil.
3. It never ends and never prints `done`. It prints the three values and then spins at full speed. A closed channel's case is always ready, so the `select` picks it at once, hits `continue` and goes round again without ever blocking. Setting the variable to nil is what switches that case off.

Checked: `q30.go`, 1000 runs: `b 2, b 3, a 1` 652 times, `b 2, a 1, b 3` 344 and `a 1, b 2, b 3` 4, always with `done` last. `q30-counter.go` printed the three values, went round the loop about 102 million times in 2 seconds, and was stopped by its watchdog (exit status 3) without printing `done`.

## Q31

Orders 1, 2 and 4 are possible. Orders 3 and 5 are impossible.

The rule: one goroutine's sends arrive in the order it made them, and sends from different goroutines have no order between them. On an unbuffered channel a goroutine cannot start its next send until the previous one has been received. Order 3 puts `x2` before `x1` and order 5 puts `y2` before `y1`.

Checked: `q31.go`, 5000 runs: order 1 came up 4977 times, order 2 came up 9 times, other mixes that keep each goroutine's own order 14 times, and orders 3 and 5 never. Order 4 never appeared either, but nothing forbids it. It is only unlikely, because the goroutine started last usually runs first.

## Q32

1. The three `worker` lines, in an order that varies, then `fatal error: all goroutines are asleep - deadlock!` and exit status 2. `all done` never prints, because it comes after `wg.Wait()`, which never returns.
2. The WaitGroup is passed by value. Each `go worker(i, wg)` copies it, so each worker calls `Done` on its own copy and `main`'s counter stays at 3.
3. Pass a pointer: `func worker(id int, wg *sync.WaitGroup)` and `go worker(i, &wg)`. Both places must change, or it does not compile. From Go 1.25 there is also `wg.Go(func() { ... })`, which does the `Add` and the `Done` itself, so there is nothing to pass around. That version is `q32-wggo.go`.

`go vet q32.go` reports this bug, on purpose: `worker passes lock by value: sync.WaitGroup contains sync.noCopy`, and a second line for the call that copies it.

Checked: `q32.go`, 100 runs: three `worker` lines and then the deadlock error every time. The most common order was `worker 2, worker 0, worker 1` (67 runs). `q32-wggo.go` printed three `worker` lines and `all done` in 100 of 100 runs.

## Q33

1. `A` and `B` print, in either order, because the two goroutines are independent. `C` never prints.
2. With `fatal error: all goroutines are asleep - deadlock!` and exit status 2. The second goroutine never calls `Done`, so the counter stays at 1 and `Wait` never returns. This is a fatal error, not a panic: `recover` cannot catch it and deferred functions do not run.

Checked: `q33.go`, 100 runs: `B` first in 91 and `A` first in 9, never `C`, and the deadlock error every time. `go run q33-recover.go panic` printed `recovered: send on closed channel` and ran its deferred function. `go run q33-recover.go deadlock` did neither.

## Q34

1. `working` and `main exits` are guaranteed. `working` prints before the close, and `main` cannot get past `<-done` until the close has happened. `main exits` is the last thing `main` does. `after close` and `cleanup` are not guaranteed: `close(done)` releases `main`, and from that moment `main` can print its line and exit, which kills the goroutine wherever it is.
2. Make the close the last thing the goroutine does. With the `defer` kept: delete the `close(done)` line and put `defer close(done)` as the first line of the goroutine. Deferred calls run in reverse order, so the close runs after `cleanup` has printed.

Checked: `q34.go` printed all four lines in 1000 of 1000 runs, so the bug does not show in a normal run. `q34-slow.go` gives the goroutine 1 ms of work after the close, and it printed only `working` and `main exits` in 300 of 300 runs. With the close moved to the very end of the goroutine, all four lines printed in 300 of 300.

## Q35

1. `three`, `two`, `one`, `four`, and the order is guaranteed. Deferred calls run in reverse order when the function returns, so `close(done)` runs last. `main` is released only after everything else has printed.
2. After the swap the goroutine prints `two`, then closes `done`, then prints `one`. Everything except `one` is guaranteed. `one` now runs after `main` has been released, so the program can exit before it prints.

Checked: `q35.go` printed the same four lines in 300 of 300 runs. `q35-swapped.go` printed `one` in 1000 of 1000 runs, but `go run q35-swapped.go slow` lost it in 300 of 300.
