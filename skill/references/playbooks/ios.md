# iOS playbook

The repo's own way always wins: read the repo notes first.

## Read the project first

- Xcode project or workspace, schemes, targets, SwiftUI or UIKit, dependency manager (SPM,
  CocoaPods), architecture of one existing feature with its tests.

## Build and test (in the reference clone)

- `xcodebuild -scheme <scheme> -destination 'platform=iOS Simulator,name=<device>' test`
- Pods: `pod install` only if the repo uses CocoaPods and the clone lacks `Pods/`.

## Run and observe

- `xcrun simctl boot <device>`, install the built app with `xcrun simctl install booted <app>`,
  launch with `xcrun simctl launch booted <bundle id>`.
- Screenshots: `xcrun simctl io booted screenshot <file>` into the project's `assets/`.

## Explaining iOS choices

Reviewers ask about: main-thread UI updates, memory (retain cycles in closures), state ownership
in SwiftUI (`@State`, `@StateObject`, `@ObservedObject`), accessibility, and what the tests cover.
