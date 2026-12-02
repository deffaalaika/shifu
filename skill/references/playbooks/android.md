# Android playbook

How to build, verify and explain Android work. The repo's own way always wins over this file:
read the repo notes first, and when they disagree, follow the repo and say so in the course.

## Read the project first

- Modules: `settings.gradle(.kts)`. Variants: `buildTypes` and `productFlavors` in the app's
  `build.gradle(.kts)`. Pick the debug variant of the default flavor unless the repo notes say
  otherwise.
- Application id and launcher activity: `applicationId` (plus any `applicationIdSuffix` for debug)
  and the activity with the `LAUNCHER` intent filter in `AndroidManifest.xml`.
- UI toolkit per module: Compose (`@Composable`, `compose = true`) or Views (`res/layout`,
  ViewBinding). Never mix in a module that uses only one.
- Architecture: find one existing feature (screen, state holder, data source, tests) and copy its
  shape. Name it in the course as the model.
- DI (Hilt, Koin, Dagger, manual), async (coroutines and Flow, RxJava, LiveData), and test libraries
  (JUnit 4 or 5, MockK or Mockito, Turbine, Robolectric) as the repo already uses them.
- KMP: shared code lives in `commonMain` with `expect`/`actual`. Android-side checks do not verify
  iOS; say so in the course.
- Java legacy modules: write Java there. Do not convert files to Kotlin unless the task asks.

## Build and test (in the reference clone)

- Always the wrapper: `./gradlew`. JDK from `gradle.properties` (`org.gradle.java.home`) or the
  toolchain; check `java -version` when the build complains about the JVM.
- `local.properties` (`sdk.dir`) and other untracked files come from the profile's copy list.
- Private repositories: if `settings.gradle(.kts)` reads credentials from `local.properties` (a
  GitHub Packages or private Maven URL with `username`/`password`), the build only works with
  that file copied in. Never print its values. If dependency resolution fails with 401 or 403,
  stop and tell the developer which file and keys are missing; do not ask them to paste secrets
  into the chat.
- Targeted tasks, not `clean build`:
  - compile: `./gradlew :app:compileDebugKotlin` (or `compileDebugJavaWithJavac`)
  - unit tests: `./gradlew :feature:login:testDebugUnitTest --tests "*LoginViewModelTest*"`
  - lint and style: the repo's check tasks (`lintDebug`, `ktlintCheck`, `detekt`), never
    `*Format`, `*Apply` or auto-correct.
- Run the tests of every module the commit touches, at every commit. A commit is only done when
  its compile and tests pass.
- Record counts from the output ("12 tests, 0 failures"), not from expectation.

## Run on a device

- `adb devices`. Use a physical device first if the profile says so and one is connected.
- Emulator, in the background (headless unless the profile says window):
  ```bash
  "$ANDROID_SDK/emulator/emulator" -avd <avd> -no-snapshot-save -no-boot-anim -no-window &
  adb wait-for-device
  until [ "$(adb shell getprop sys.boot_completed | tr -d '\r')" = "1" ]; do sleep 2; done
  adb shell input keyevent 82
  ```
  `ANDROID_SDK` is the SDK path from `shifu detect env`.
- Read the whole crash, not the first line: `adb logcat -d | grep -A30 "FATAL EXCEPTION"`, and the
  system lines around it. For example `MediaPlayerService: Request requires
  android.permission.INTERNET` explains a bare `setDataSource failed`: the merged manifest lacks a
  permission that a library needs but does not declare.
- Install and launch:
  ```bash
  ./gradlew :app:installDebug
  adb shell monkey -p <applicationId> -c android.intent.category.LAUNCHER 1
  ```
- Navigate: `adb shell uiautomator dump /sdcard/ui.xml && adb pull /sdcard/ui.xml <shifu home>/tmp/`
  to find bounds (not into `assets/`: everything there is published on the website), then `adb shell input tap <x> <y>`, `adb shell input text '<text>'`,
  `adb shell input keyevent KEYCODE_BACK`.
- Crashes: `adb logcat -d -t 300 '*:E'`.
- Stop the emulator when done: `adb emu kill`.

## Library modules

A library module has no launcher. Verify it through the app that hosts it (the repo's sample
app, or the consumer app in another repo); if there is none, rely on its unit tests and say in
the course which on-device check the developer should do. `adb shell monkey` answering "No
activities found to run" is the evidence that an app has no launcher yet.

## Before and after screenshots

Only when the task changes something visible, and only if the profile allows sharing screens.

1. Before: in the reference clone at the base commit (before your first commit), install, reach
   the screen, then
   `adb exec-out screencap -p > "<shifu home>/projects/<id>/assets/before.png"`.
   On devices with several displays (foldables), `screencap` without `-d` writes a warning into
   the PNG and corrupts it: list the ids with `adb shell dumpsys SurfaceFlinger --display-id` and
   use `adb exec-out screencap -d <id> -p`.
2. After: same screen, same data, after the last commit: `after.png`.
3. Reference both in the Overview with `@screen`.

Use test accounts and debug builds, never production data.

## Screenshot tests

Use Roborazzi, Paparazzi or Compose Preview Screenshot Testing only if the repo already has them
(`recordRoborazziDebug`, `verifyRoborazziDebug`, `recordPaparazziDebug`). New golden images are
binary: mark them `@generated` and give the record command in the step. Never add a screenshot
library to the reference just to take your own screenshots.

## Never in the course

Anything you added only to verify: temporary logs, test hooks, screenshot tooling, changes to
`local.properties`, IDE files (`.idea/`), build outputs. If you added it in the clone, remove it
before the final commits.

## Explaining Android choices

Reviewers on Android teams ask about these; answer them in Why or "Reviewer asks":
- lifecycle: why collect with `repeatOnLifecycle` or `collectAsStateWithLifecycle`
- state vs events: what survives rotation and process death (`SavedStateHandle`)
- threading: which dispatcher, and why not the main thread
- resources: strings in `strings.xml` (translations), dimensions and colors from the theme
- accessibility: content descriptions, touch target size, error announcements
- tests: what the test proves and what it does not

## Multi-repo work

When the app consumes a library from another repo as a published artifact (AAR or Maven), the
course must follow the team's publish flow: change and publish the library first (in its own
module and commit), then the app. In the reference, publish to `mavenLocal()` only if the repo
already supports it, and say so. Never publish to a shared registry.
