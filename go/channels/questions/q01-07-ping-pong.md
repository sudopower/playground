# Questions 1 to 7: on ping-pong/main.go

Questions 1 to 7 have no program of their own. They were asked about your own program, `../ping-pong/main.go`, as it was at the time: with `const maxTurns = 4`. The file has `maxTurns = 5` today (that is the question 13 version, also kept as `q13.go`), so set the constant back to 4 before you work through them.

Each change described below starts from that program as written, unless the question says otherwise. The questions build on each other, so take them in order: a later question can give away part of an earlier answer.

Answers: [ANSWERS.md](ANSWERS.md), under Q1 to Q7.

## Q1

Topic: T5 (tracing values)

With `maxTurns = 4`, how many values travel through `table` in total, and which player calls `close(table)`?

## Q2

Topics: T1 (unbuffered send and receive), T2 (deadlock detection)

Suppose you swap the two lines `go player("a", table)` and `table <- 1` in `main`, so `table <- 1` comes before `go player("a", table)`:

```go
table := make(chan int)
table <- 1
go player("a", table)
player("b", table)
```

What happens when you run it, and why?

## Q3

Topic: T3 (close and range)

In the program as written, at the moment player a calls `close(table)`, what exactly is player b (the `main` goroutine) doing? And what chain of events takes the program from that `close` to exiting?

## Q4

Topic: T4 (close safety)

A send on a closed channel panics. The line `close(table)` closes `table` and the line `table <- turn + 1` sends on it, and two goroutines run this same function. Why can those two lines never collide in your program?

## Q5

Topic: T6 (buffered vs unbuffered)

Change the line `table := make(chan int)` in `main` to a buffered channel: `table := make(chan int, 1)`. Does the program still print turns 1 to 4? What, if anything, changes in the output, and why?

## Q6

Topic: T3 (close and range)

Back to your original unbuffered program. Suppose you delete these four lines from `player`, so nobody ever closes the channel and there is no turn limit:

```go
if turn > maxTurns {
	close(table)
	return
}
```

Describe what the program does. Does it deadlock, panic, exit, or something else?

## Q7

Topic: T6 (buffered vs unbuffered)

Take the buffered version from question 5 (`table := make(chan int, 1)`) and swap the same two lines as in question 2 again, so the serve `table <- 1` comes before `go player("a", table)`:

```go
table := make(chan int, 1)
table <- 1
go player("a", table)
player("b", table)
```

Compare it with the unbuffered program in question 2. What happens now, and why?
