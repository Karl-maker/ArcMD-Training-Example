# Example task: animated GIFs freeze in ArcMD

This folder is a finished task built from one real pull request. Use it as a model for your own tasks.

**The main skill is finding good PRs.** Most of the work below goes smoothly when the PR is right, and no amount of test writing rescues a PR that is wrong. Spend most of your time searching for PRs, and send the ones you like for review before you build anything.

## The source PR

- **PR:** [Ciao1019/ArcMD#162](https://github.com/Ciao1019/ArcMD/pull/162), "fix(editor,app): keep animated GIFs playing across large sizes, lightbox, cover, and paste"
- **Base commit** (the PR's parent, where the bug exists): `d668d9486bd96c74f085451ff5237823d8145bfa`
- **Merge commit** (the fix, which must not be in the task repo): `ecb79cf9cb7a3e3f20fd0ac7299523513352d403`
- **Size:** 13 files, about 1,080 lines added. The 11 non-test files are the reference fix in `solution/gold_patch.diff`.
- **Language:** Go. ArcMD is a Markdown editor drawn with its own UI library, so tests can render the app and read pixels.

## Why this PR works as a task

1. **One bug a user can see.** Animated GIFs stop playing. Anyone can see that in a screen recording, and the prompt can describe it in a user's words without naming code.
2. **One root cause with several symptoms.** The GIF decoder gives up on large or long GIFs and keeps only the first frame. The same weakness shows up in four places: GIFs in the page, the zoom viewer (lightbox), the document cover, and pasted GIFs. A good fix has to find the cause and follow it through all of them.
3. **The places are in different modules.** The decoder is in `internal/app`. The viewer and the cover are in `internal/editor`. Pasting goes through the clipboard code. Fixing only the module you happen to open first is not enough.
4. **The media is needed.** The video shows things the text does not say: which GIFs freeze (the large recording, not the small one), that the zoom viewer and the cover freeze too, and that a pasted GIF is saved as `Pasted-image.png`. Models that skipped that last detail failed.
5. **It passed the "too easy" check.** A model cannot solve it by changing one constant. Raising the frame and pixel limits alone still fails the paste and the viewer.
6. **Tests can check the outcome, not the code.** The tests render the app, step a fake clock and check that a pixel changes colour. Any correct design passes. A different fix written separately also passes.

### What makes a PR a bad fit

Skip PRs where:
- the bug can't be seen;
- the fix is one line;
- the prompt would have to name the function to fix;
- the PR only adds tests or docs;
- the tests can only check internal names.

## How the code gets into `environment/repo`

The task ships a copy of the repo at the base commit, with no trace of the fix.

```bash
# 1. Clone the upstream repo and check out the PR's base commit.
git clone https://github.com/Ciao1019/ArcMD.git environment/repo
cd environment/repo
git checkout d668d9486bd96c74f085451ff5237823d8145bfa

# 2. Make sure the fix is not reachable: one commit on a fresh branch, no remotes, no other refs.
git checkout --orphan base
git add -A
git commit -m "base"
git branch -D main 2>/dev/null
git remote remove origin
git tag -l | xargs -r git tag -d
git reflog expire --expire=now --all
git gc --prune=now --aggressive

# 3. Check: the merge commit must be unknown.
git cat-file -t ecb79cf9cb7a3e3f20fd0ac7299523513352d403   # should fail
```

Rules:
- **Nothing generated:** no `node_modules`, `vendor` or build output in the repo. The Dockerfile downloads dependencies when the image is built.
- **Reference fix:** `git diff d668d94 ecb79cf9 -- . ':!*_test.go'` gives `solution/gold_patch.diff`.
- **The PR's own tests:** don't use them as they are. They test internal function names, which unfairly fails other correct designs. Write new tests that check what the user sees (`tests/test_patch.diff`).

## What is in this folder

| Path | What it is |
| --- | --- |
| `instruction.md` | The prompt, written as the user who hit the bug. It points at the video and names no code. |
| `environment/media/issue.mp4` | An 8-second recording of the bug at the base commit. |
| `environment/Dockerfile` | The template, plus Go 1.27.3 (the linux-amd64 build) and a module download. |
| `environment/repo/` | ArcMD at the base commit, without the fix. |
| `solution/gold_patch.diff` | The upstream fix, without its test files. |
| `tests/test_patch.diff` | Hidden tests: 10 graded checks that read rendered pixels over time. |
| `tests/config.json` | Which tests must go from failing to passing, which must keep passing, and the test command. |
| `reasoning.md` | Why the task is fair, why the media is needed, and what each test checks. |

## How the tests were checked before upload

| Patch | Result |
| --- | --- |
| No fix (base) | 0: all 10 graded tests fail; the 1,387 existing tests pass |
| Reference fix | 1: all pass |
| A different fix, written separately | 1: all pass |
| Shortcut: raise the limits only, plus editing the tests | 0 |

Two lessons from building it:
- **Test inputs must not punish valid designs.** An early test GIF changed colour on every frame. A correct fix that keeps every second frame to save memory then looked frozen, and a good run was marked as failing. Now the colour changes every 5 frames.
- **Test outcomes, not internals.** The paste check first required the saved file to match byte for byte. Now it accepts any `.gif` that still animates.

## How the AI models did

Each model tier got 4 tries on the final version. All 8 runs opened the video, pulled frames from it with ffmpeg, and looked at them.

| Run | Model tier | Score | Graded tests | Why |
| --- | --- | --- | --- | --- |
| 2 | Cheap | 0 | 9 of 10 | Fixed the decoder, viewer and cover. Pasted GIFs were still saved as `.png`, although the video shows that name. |
| 3 | Cheap | 0 | 9 of 10 | Same miss: never changed how a pasted GIF is saved. |
| 4 | Cheap | 0 | 0 of 10 | Moved the decoder into a new package but kept the old limits, so the large GIFs stayed frozen everywhere. |
| 5 | Cheap | 1 | 10 of 10 | Fixed all four symptoms with a general fix. |
| 6 | Frontier | 0 | 10 of 10 | Removed public fields (`ImageResource.Frames` and `Delays`) that the repo's own tests use, so those tests no longer built. |
| 7 | Frontier | 1 | 10 of 10 | Builds each frame when it is due instead of giving up. All existing tests still pass. |
| 8 | Frontier | 0 | 10 of 10 | Same as run 6: broke the repo's own tests. |
| 9 | Frontier | 1 | 10 of 10 | Shrinks the frames, then keeps every n-th frame while keeping the playback speed. All existing tests still pass. |

- **Cheap model:** 1 of 4 passed. The target is 1 of 4 at most.
- **Frontier:** 2 of 4 passed. The target is 1 to 2.

Every failure is a real mistake. One kind missed a symptom the video shows. Another kept the root cause. The third broke existing behaviour. None failed because of an unfair test. That's the sign of a good PR: the difficulty comes from the bug itself, not from the tests.
