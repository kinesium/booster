# Releases

booster follows the
[release specification of kinesium](https://github.com/kinesium/.github/blob/main/RELEASES.md):
the daily work is on `develop`, `main` holds only what was released, and a release is a
pull request from `release/<number>` to `main`. This page has what the specification leaves
to each project.

## What booster declares

The maintainers are the two owners of the GitHub organisation
[kinesium](https://github.com/kinesium).

The number comes from two places. The entry on top of [CHANGELOG.md](../CHANGELOG.md) gives
the major and the minor, and the change that completes a new feature adds that entry, with a
few words on what is new. The patch is one more than that of the newest tag, so a fault or a
small improvement needs nothing. `go run ./internal/release next` says the next number, with
the tags that GitHub has now, and `release/<number>` has to carry exactly that one.

The full checks cover both systems that booster ships for. On Linux they are the CI of the
release commit (`.github/workflows/ci.yml`), and on macOS `make check build`, on a Mac with
Apple silicon.

A release has two files, `booster-linux-amd64.tar.gz` and `booster-darwin-arm64.tar.gz`. A
booster that updates itself looks for these names at `/releases/latest`, so they never
change.

## The review

The review reads everything since the last tag as one change, first where a fault costs the
most:

- the update: a version that cannot take over, ends a program that runs, or leaves no way
  back, since every installed booster gets it by itself;
- what booster keeps: the cards, the sessions and their way back, the layout and the
  settings, and a new form of a file that the version before cannot read;
- what belongs to others: the files that the code room saves, the checkouts, and the settings
  of Claude Code, pi and kalfa that booster writes;
- what an agent is told or allowed: a prompt that reaches another session, and work that
  starts without the yes it needs;
- who reaches the core: its socket, its port with the token, and what the page takes from
  outside;
- the commands and the JSON that kalfa and scripts call.

A fault in one of these is bad, and so is private content in the repository or in a file of
the release. It is proved in an instance of its own, never in the booster that is in use.

## The two results

Someone with write access writes both, with the login of `gh`, for the full id of the
release commit:

```sh
go run ./internal/release checks <commit>
go run ./internal/release review <commit> good "<one public sentence>"
go run ./internal/release review <commit> bad "<one public sentence>"
```

`checks` runs on a Mac. It gets the commit from GitHub into an empty folder, runs
`make check build` there with no test from the cache, and waits for the CI of the commit. A
last change of only pages starts no CI by itself, so the command then starts one on the
release branch. It uses every core, so it takes the lock `/tmp/agents-full-suite.lock` and
waits while another full suite has it. Started under that lock, it does not wait for itself.

The result is good when everything passed, and bad when a check failed. The command ends
with an error and writes nothing when nothing was judged: the branch or its number is not
right, the packages could not be loaded, or the CI was cancelled. The lid of the Mac stays
open until the end. The command keeps an idle Mac awake, but a closed lid puts it to sleep
all the same, and tests with a time limit then fail without a fault. So a failure in a run in
which the Mac slept writes nothing either, and the checks run again.

When a repair is urgent and the checks or the review cannot run in time, a maintainer sets
the result by hand, in their own terminal and with the reason:

```sh
go run ./internal/release checks <commit> --urgent "<reason>"
go run ./internal/release review <commit> --urgent "<reason>"
```

The command shows what the commit has now and asks for the number of the release. Only that
answer writes the result, which then says `urgent: <reason>`. Without a terminal, as in the
shell of an agent, it writes nothing. This is no lock: a program can make a terminal, or write
the result with `gh`, and GitHub cannot tell it from the person whose login it has.

The branch of an urgent release starts from `main`. Once it is out, `main` is merged into
`develop`, so that the next release finds the same files there.

## The publication

The merge of the pull request, as a merge commit, starts `.github/workflows/release.yml`,
and nothing else does. Its first job goes on only when all of this holds:

- the commit is the merge of a pull request from `release/<number>` into `main`;
- `main` has the same files as the release commit, which is the head of that pull request;
- both results are good on the release commit;
- the number is the next one, and no other commit has its tag.

Then it makes the tag, builds both files from it, and publishes them together. The build for
macOS needs a Mac of GitHub.

The release names the merge commit as its target. Every installed booster reads the commit
there and compares it with the versions that were taken back on its machine, so that none of
them comes again by itself. Without a target GitHub writes the default branch into that field.
So the workflow reads the draft back, and publishes it only when it names the full commit.

A run that fails on the way is repeated, which keeps the commit, the number and the file that
is there already:

```sh
gh run rerun <run> --repo kinesium/booster --failed
```

That is the way when no Mac was free, for which GitHub cancels the job after some 15 minutes
and nothing asks again by itself, and after each other failure of GitHub. A built file is kept
for seven days; after that the whole run is repeated, without `--failed`. No repeat changes a
release that is out, and one that comes after a newer release does not become the latest.

When the first job refuses, nothing is out and there is no tag. Its log has each reason. With
a result that was missing, the run is repeated once it is there; every other reason needs a
new release pull request.

GitHub refuses the tag to the workflow when `develop` has other files in `.github/workflows`
than the release. So no change of them is merged into `develop` from the start of a release
branch until the release is out. When one is there already, as it can be for an urgent release
from `main`, a maintainer makes the tag on the merge commit with their own login, and the run
is repeated as above:

```sh
git fetch origin main
git push origin <merge commit>:refs/tags/v<number>
```

GitHub can then refuse the draft too, since it names that commit as its target: other
projects saw this, also for a tag that was there. The job `publish` says so, nothing is out,
and a repeat does not help. A maintainer then publishes the files that the run built, with
their own login, which needs the scope `workflow`. Nobody has tried this way yet:

```sh
export GH_REPO=kinesium/booster
gh auth refresh --hostname github.com --scopes workflow
gh run download <run> -n linux -n macos -n notes -D packed
gh release create v<number> packed/*/booster-*.tar.gz --draft --verify-tag \
  --target <merge commit> --title "booster <number>" --notes-file packed/notes/notes.md \
  --generate-notes --notes-start-tag <the tag before>
gh release view v<number> --json isDraft,targetCommitish,assets
gh release edit v<number> --draft=false --latest
```

The last command follows only when the draft names the full merge commit and has both files,
since nobody can change a release that is out. When a newer release is out already, it ends
with `--latest=false`.

A pull request that changes how a release is made builds the file for Linux as a trial, with
no tag and no release.
