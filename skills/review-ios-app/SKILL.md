---
name: review-ios-app
description: Scan an iOS app (SwiftUI/UIKit, xcodegen, React Native, Expo or Flutter) for App Store rejection risks and Xcode Cloud pitfalls with the offline review-ios-app CLI, then fix what it finds. Use this whenever the user is about to submit or resubmit to the App Store or TestFlight, received an App Review rejection (Guideline 2.1, 3.1.1, 3.1.2, 4.8, 5.1.1 or an ITMS-9xxxx email), asks whether Apple will reject something, is adding permissions, Info.plist usage descriptions, a privacy manifest, Sign in with Apple, accounts, subscriptions or a paywall, or an Xcode Cloud run fails at clone, post-clone or upload, even if they never mention the tool.
---

# review-ios-app

`review-ios-app` is a deterministic, offline linter. It reads the project (Info.plist,
build settings, entitlements, privacy manifests, dependencies, source code, ci_scripts) and
reports risks that real App Review rejections and failed uploads were made of. Each finding
names the Guideline, the file and line, and a fix. Findings marked *heuristic* are a strong
hint, not a certainty, which is why they are warnings.

It reduces the chance of a rejection; it cannot promise approval. Say so in those words when
you report results, because a user who reads "no issues found" as "approved" will be hurt by it.

## 1. Make sure the CLI is installed

```bash
command -v review-ios-app || go install github.com/tel0955850213/review-ios-app/cmd/review-ios-app@latest
```

`go install` puts the binary in `$(go env GOPATH)/bin`; call it by that full path if it is not on
PATH. If Go itself is missing, ask before installing a toolchain on the user's machine
(`brew install go` on macOS).

## 2. Scan

Scan the folder that holds the app. In a monorepo you can pass the repo root: the tool picks the
app, skips backends, and lists any other app it skipped in `diagnostics` (scan those on their own
if they matter).

```bash
review-ios-app --format json <path>
```

Read the JSON yourself and show the user a summary. Use the default text output when the user wants
to see the raw report.

| Exit | Meaning |
|---|---|
| 0 | nothing at or above `--fail-on` (default `error`) |
| 1 | findings at or above `--fail-on` |
| 2 | usage error, or no iOS project at that path: ask which folder holds the app |

## 3. Report

Lead with errors (likely rejections or failed uploads), then warnings. For each one give what is
wrong, where, the Guideline, and the fix in a sentence. Use `review-ios-app explain <RULE>` when
the user asks why, or when the fix isn't obvious: it has Apple's reasoning and an anonymized real
case. Group repeats (six vague usage descriptions are one problem, not six).

## 4. Fix

Fix what is mechanical and clearly safe: a missing or vague usage description, a privacy manifest
entry, a Restore Purchases button, Terms of Use / EULA and privacy policy links on the paywall, a
development URL left in release code, a ci_scripts file without the executable bit, a Homebrew
install in ci_scripts.

Write usage descriptions about the feature, not the permission: "Scan receipts to attach them to
your expenses", not "This app needs camera access". If you can't tell what the feature does from
the code, ask.

Some fixes are the user's decision, because they change the product, a legal declaration or how
secrets are handled. Explain the finding and ask before you:

- add Sign in with Apple (RIA010) or design account deletion (RIA011)
- answer export compliance (`ITSAppUsesNonExemptEncryption`, RIA003): `NO` fits apps that only use
  HTTPS and Apple's crypto, but the user is the one declaring it
- remove an entitlement or a feature (RIA050, RIA020, RIA040)
- commit a `.env` or any key (RIA075): follow the project's own rules on secrets; writing values
  from Xcode Cloud workflow variables in `ci_post_clone.sh` keeps keys out of git

Keep the project's conventions (its CLAUDE.md / AGENTS.md, commit style, xcodegen or Expo config
instead of generated files). For Expo, set Info.plist keys in `app.json` (`ios.infoPlist`) or the
package's config-plugin options, not in a generated `ios/` folder that prebuild overwrites.

## 5. Re-scan

Run the scan again after fixing. Stop when no errors remain, and tell the user which warnings are
left and why (a decision they still owe you, or a likely false positive).

## Suppressing a finding

When the user agrees a finding doesn't apply, add it to `.review-ios-app.yml` in the scanned
folder rather than ignoring it silently:

```yaml
skip: [RIA040]
ignore_paths: ["Demo/**"]
```

One-off: `--skip RIA040,RIA041` or `--only RIA010`. Clear false positives are worth reporting at
https://github.com/tel0955850213/review-ios-app/issues.

## Xcode Cloud checks

RIA070–RIA075 run only when the project uses Xcode Cloud (`xcshareddata/xcodecloud/` or
`ci_scripts/`). They catch runs that would fail before building, which still burns a build number
and compute hours: an uncommitted project or workspace, no shared scheme, a ci script that isn't
executable, Homebrew in ci_scripts, an uncommitted Podfile.lock, a `.env` that never reaches the
build. Never start an Xcode Cloud run to "test" a fix; the local scan is the test.

Things outside the code, such as App Store Connect metadata, screenshots, the age-rating
questionnaire, App Privacy answers and Next Build Number, are not checked. Mention them when the
user is preparing a submission.
