# answers.json

`~/.shifu/profile/answers.json` is the source of truth for the personal skill. `shifu profile
check` validates it; `shifu skill render` turns it into `~/.claude/skills/shifu/`.

## Fields

| Field | Values | Meaning |
|---|---|---|
| `schema` | `1` | Format version. |
| `you.name` | text | How the senior addresses the developer. |
| `you.roles` | `android`, `ios`, `web`, `backend`, `data`, `other` | Picks playbooks. |
| `you.level` | `junior`, `mid`, `senior`, `lead` | Informs explanation depth. |
| `you.stack` | list | Languages and frameworks. |
| `you.language` | `en`, `id`, ... | Language of courses and chat. Code stays as the repo writes it. |
| `you.tone` | `casual`, `neutral`, `formal` | Voice of the senior. |
| `you.depth` | `from-zero`, `adaptive`, `concise` | How much each step explains. |
| `you.growth` | list | Skills to emphasize. |
| `rules.aiWritesCode` | `yes`, `no` | Default repo mode: `yes` = build mode, `no` = plan mode. |
| `rules.shareScreens` | `true`, `false` | May screenshots and logs be read by Claude. |
| `rules.device.prefer` | `physical`, `emulator`, `none` | Where to run apps. |
| `rules.device.emulator` | `headless`, `window` | Emulator display. |
| `rules.device.avd` | text | Emulator to boot. |
| `rules.never` | list | Things Claude must never do. |
| `git.branch` | pattern | `{slug}` and `{ticket}` are replaced. |
| `git.convention` | `repo`, `conventional`, `ticket`, `custom` | Commit message style. |
| `git.template` | text | Required for `custom`, e.g. `[{ticket}] {type}: {summary}`. |
| `git.ticket` | text | Example ticket id, e.g. `QRCC-123`. |
| `git.push` | `each-commit`, `first-and-end`, `end` | Push habit. |
| `git.pr.draftEarly` | `true`, `false` | Open a draft PR after the first push. |
| `git.pr.template` | text | PR body template. |
| `git.merge` | `squash`, `merge`, `rebase`, `unknown` | How the team merges. |
| `git.reviewers` | list | What reviewers usually ask about. |
| `repos[].name` | letters, digits, `.`, `-`, `_` | Name used in courses and clones. |
| `repos[].path` | absolute path | Where the repo lives. |
| `repos[].playbook` | `android`, `ios`, `web`, `backend`, `generic` | Verification recipes. |
| `repos[].base` | branch | Where work starts. |
| `repos[].mode` | `build`, `plan` | Overrides `rules.aiWritesCode` for this repo. |
| `repos[].copy` | relative paths | Untracked files the build needs. |
| `repos[].commands` | `build`, `test`, `lint`, `run` | The repo's own commands. |
| `repos[].dependsOn` | repo names | Repos whose artifacts this one consumes. |
| `website.port` | 1-65535 | Website port (4747 if 0). |
| `website.autostart` | `true`, `false` | Start the website at login. |
| `website.openBrowser` | `true`, `false` | Open the course after publishing. |

## Example

```json
{
  "schema": 1,
  "you": {
    "name": "Ana",
    "roles": ["android"],
    "level": "mid",
    "stack": ["kotlin", "compose", "hilt"],
    "language": "en",
    "tone": "casual",
    "depth": "adaptive",
    "growth": ["testing", "architecture"]
  },
  "rules": {
    "aiWritesCode": "yes",
    "shareScreens": true,
    "device": { "prefer": "emulator", "emulator": "headless", "avd": "Pixel_8_API_35" },
    "never": ["publish artifacts", "edit the payments module"]
  },
  "git": {
    "branch": "feature/{ticket}-{slug}",
    "convention": "custom",
    "template": "[{ticket}] {summary}",
    "ticket": "APP-123",
    "push": "each-commit",
    "pr": { "draftEarly": true, "template": "" },
    "merge": "squash",
    "reviewers": ["naming", "tests", "error states"]
  },
  "repos": [
    {
      "name": "app",
      "path": "/Users/ana/AndroidStudioProjects/app",
      "playbook": "android",
      "base": "develop",
      "mode": "build",
      "copy": ["local.properties", "app/google-services.json"],
      "commands": {
        "build": "./gradlew :app:assembleDebug",
        "test": "./gradlew :app:testDebugUnitTest",
        "lint": "./gradlew ktlintCheck detekt",
        "run": "./gradlew :app:installDebug"
      },
      "dependsOn": []
    }
  ],
  "website": { "port": 4747, "autostart": false, "openBrowser": true }
}
```
