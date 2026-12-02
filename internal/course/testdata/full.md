---
title: Show an inline error on the login screen
mode: build
language: en
practice: true
repos:
  - name: app
    base: main
    branch: feat/login-inline-error
---

# Overview

Users who mistype their password only see a toast that disappears. We show the error
under the password field instead, and keep it until they type again.

@screen before.png Before: the toast disappears after two seconds
@screen after.png After: the error stays under the field

# Setup

Start from an up-to-date main:

```bash
git switch main
git pull
git switch -c feat/login-inline-error
```

# Module: Model the error in the ViewModel

The ViewModel owns the screen state, so the error belongs there first.

## Step: Add the error to the UI state

### What

Add `passwordError: String?` to `LoginUiState`.

@code app/src/main/java/com/example/login/LoginUiState.kt

### Why

The screen renders from one immutable state object. A nullable field keeps "no error"
cheap to express and impossible to forget in `copy()`.

### Watch out

Keep the default `null`, or every existing constructor call breaks.

@concepts ui-state

## Step: Set and clear the error

### What

Set the error when login fails; clear it when the password changes.

@code app/src/main/java/com/example/login/LoginViewModel.kt#2

```kotlin
# this is a Kotlin comment that looks like a heading
@code not/a/directive.kt
```

### Why

Clearing on input is what makes the message feel responsive instead of nagging.

### Verify

`./gradlew :app:testDebugUnitTest --tests "*LoginViewModelTest*"` passes.

@concepts ui-state, stateflow

## Commit

@push now

### Why here

State and logic compile and are tested on their own; the UI comes next.

### Push

Pushing now backs the work up and lets CI run the unit tests.

## Reviewer asks

### Why not a one-shot event for the error?

Because the error must survive rotation; an event would be consumed once and lost.

# Module: Show the error under the field

## Step: Render the supporting text

### What

Pass the error to the text field's `supportingText` and `isError`.

@code app/src/main/java/com/example/login/LoginScreen.kt

### Why

Material's text field already has an error slot with the right color and accessibility.

## Commit

@push now

### Why here

The feature is complete and visible.

# Pull request: Show login errors inline

Shows wrong-password errors under the password field instead of a toast.

# Practice

## Quiz: Why does the error live in the UI state instead of a one-shot event?

- [ ] Events are slower to deliver
- [x] It must survive configuration changes
- [ ] Toasts cannot show errors

### Explain

State is re-rendered after rotation; an event is consumed once.

## Essay: When would you clear the error, and why there?

### Key points

- On password change
- Not on every recomposition

### Model answer

Clear it in `onPasswordChange`, because that is the user's first corrective action.

# Concepts

## ui-state: UI state

One immutable object that fully describes what the screen shows.

## stateflow: StateFlow

A hot flow that always holds the latest value.
