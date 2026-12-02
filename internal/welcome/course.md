---
title: Welcome to shifu
mode: build
language: en
practice: true
repos:
  - name: greeter
    base: main
    branch: feat/polite-greeting
---

# Overview

This page is a small, complete example of what you get for every task you give `/shifu`.

Before you saw anything, Claude built the task in a separate copy of your repo, ran the build,
the tests and the app, and showed you the result. Only after you accepted it did it write this
page. Your own folder and branches were never touched. Now you build the same thing yourself,
one step at a time:

- **What** says what to do. The code is right there, and copying it is fine.
- **Why** is the part to read twice. It is what you say when a reviewer asks about the change.
- **Check** tells you how to see that the step worked. **Watch out** names the usual mistake.
- Tick a step with the square on its left. Finished steps get the master's seal, and the page
  remembers where you stopped.
- A **commit card** closes every module: what to stage, the message, and whether to push now.
- **Ask senior** copies a ready command. Paste it in Claude Code and type your question.

Keyboard: `j` and `k` move between steps, `x` ticks the current one, `/` searches, `?` lists
the rest.

# Setup

There is nothing to set up for this example. In a real project this section creates your
branch from the same base the reference used:

```bash
git switch main
git pull
git switch -c feat/polite-greeting
```

# Module: Add the greeting

The home screen needs one line of text that greets the user by name.

## Step: Create the greeting function

### What

Create `Greeting.kt` with a function that turns a name into the greeting.

@code src/main/kotlin/Greeting.kt

### Why

A plain function with no Android or UI dependency is the easiest code to test and to reuse.
The screen will only call it; all the decisions about wording live here.

### Check

The project still builds.

### Watch out

Keep it a pure function: no logging, no reading settings. The tests in the next module rely on
the same input always giving the same output.

@concepts pure-function

## Commit

@push now

### Why here

The function compiles on its own and nothing depends on it yet, so this commit cannot break
anything.

### Push

The first push creates your branch on the remote. From then on, CI checks every commit.

# Module: Make it polite and safe

## Step: Handle blank names

### What

Trim the name, and fall back to a plain "Welcome" when nothing is left.

@code src/main/kotlin/Greeting.kt

### Why

Names come from a text field, so they arrive with spaces or empty. Handling that here keeps
every screen that shows a greeting correct, instead of fixing it at each call site.

@concepts pure-function

## Step: Pin the behavior with tests

### What

Add two tests: blank names, and names with spaces around them.

@code src/test/kotlin/GreetingTest.kt

### Why

Each test names one rule from the step before. When a reviewer asks "what about an empty
name?", the test is the answer.

### Check

```bash
./gradlew test --tests "GreetingTest"
```

Two tests, both passing.

@concepts unit-test

## Commit

@push now

### Why here

The behavior and the tests that prove it land together, so the commit is green and explains
itself.

## Reviewer asks

### Why not handle the blank name in the screen?

Because every place that shows a greeting would have to repeat the check. Putting the rule in
the function means it is written once and tested once.

# Pull request: Greet users politely on the home screen

Adds `greeting(name)` for the home screen header.

- Trims the name and falls back to "Welcome" when it is blank
- Covered by `GreetingTest`

# Practice

## Quiz: When should you tick a step as done?

- [ ] As soon as you have read it
- [x] After you made the change and the Check passed
- [ ] Only after the pull request is merged

### Explain

The seal means "I did this and saw it work". That is what makes the page a reliable record of
where you are.

## Essay: Why is `greeting` easy to test?

### Key points

- It is a pure function: same input, same output
- It has no Android or UI dependency

### Model answer

It only depends on its argument and returns a value, so a test can call it directly and compare
the result. No screen, emulator or fake is needed.

# Concepts

## pure-function: Pure function

A function whose result depends only on its arguments and that changes nothing outside itself.
Pure functions are the easiest code to test and to move around.

## unit-test: Unit test

A small, fast test of one piece of logic in isolation. It runs on your machine in seconds, so
you run it after every change.
