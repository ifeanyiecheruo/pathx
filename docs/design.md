# How pathx prevents path traversal

A program that builds file paths can be tricked into reading or writing files it never meant to touch. With pathx you choose a safe root directory once, and pathx operations cannot escape it silently:

- path operations that would escape the safe root are refused
- file system operations reject **symlinks** that would escape the safe root

In a hurry?

- [how it works](#how-it-works) gives you the minimum API surface required for safety.
- [the path traversal attack](#the-path-traversal-attack) explains the problem the api is trying to solve.
- [how to use pathx](#how-to-use-it) goes over idiomatic uses of pathx for common scenarios.

## How it works

In Go a path is a `string`, pathx has two types instead:

| Type | Is | Example |
|---|---|---|
| `OSPath` | An absolute path, and the folder it must stay in: its **root** | `/srv/uploads` |
| `OSSubPath` | A relative path that cannot climb out of what it is joined onto | `pets/cat.png` |

- Each type has a constructor that checks the text, and joining the results cannot fail, because an `OSSubPath` cannot leave the root.
- Operations on OSPath `Open`, `WriteFile`, `Remove` reject symlinks that escape the root as they run. They use Go's [`os.Root`](https://pkg.go.dev/os#Root) for this.
- An attempt to leave the root gives an `EscapeError`, so that you can tell it from an ordinary failure.
- A function that takes one of these types needs no check that it stays in the root.

```go
uploads, err := pathx.ConvertToOSPath("/srv/uploads") // fails unless it is absolute
sub, err := pathx.ConvertToOSSubPath(name) // fails for "../../etc/passwd"
image := uploads.Join(sub) // joining subpaths is always safe so no error checking is needed
data, err := image.ReadFile() // fails for a symlink that leads out

//To convert and join in one step, with one error to check, use `ConvertAndJoin`:
image2, err2 := uploads.ConvertAndJoin(name) // fails for "../../etc/passwd"
```

## How to use it

| You have | Use |
|---|---|
| A name you do not trust | `ConvertAndJoin`, or `ConvertToOSSubPath` and then `Join` |
| A folder you trust from your configuration | `ConvertToOSPath` |
| An argument from whoever runs the program | `ConvertFromWorkingDir` |
| Your own folder in a well-known place | `UserConfigDir`, `UserCacheDir`, `TempDir`, ... |
| A need for a new temporary folder | `MkdirTemp` |

Never make an `OSPath` from a name you do not trust: its root would be wherever the name leads.

A name such as `.` or `pets/..` stays in the root, but means the root itself. `RemoveAll` refuses to remove a root unless you pass `RemoveAllOptions{RemoveRoot: true}`. For anything else that should not happen to the whole folder, such as `Rename`, check for it:

```go
if image == uploads { // the name leads to the folder itself
```

For a complete program, see the [image server](../examples/image-server/)

## Leaving on purpose

pathx guards against surprises, not against you. These leave the root, and say so in the code:

- `ConvertToOSPath(folder.String(), "../shared")` makes a path with a new root
- `EvalSymlinks` follows symlinks wherever they lead
- `String` gives the text, for libraries that need it, and with it go all the checks

## What it does not do

- **Decide who may read what.** Everything below the root is reachable, so keep secrets elsewhere.
- **Notice hard links or mounts.** These put outside files in the folder without a symlink.
- **Fully protect `Rename` and `Link` between two roots.** Another program could swap in a symlink between the check and the move. Within one root there is no such gap.

## The path traversal attack

A server keeps uploads in `/srv/uploads`, and lets clients ask for them by name:

```go
data, err := os.ReadFile(filepath.Join("/srv/uploads", name))
```

A client asks for `../../etc/passwd`. Each `..` goes up one folder, so the server reads `/etc/passwd` and sends it. That is path traversal. If the server writes to the path instead, the attacker can replace its files, and may take it over.

The name can come from anywhere outside the program: a URL, a form, a file in an archive, a message, a database.

### The ways it happens

| Scenario | How it goes wrong | With pathx |
|---|---|---|
| **`..` in a name** | A client asks for `../../etc/passwd`. `filepath.Join` resolves each `..` without complaint, and gives a path outside the folder. Web routers do not reliably help: Go's cleans `/../`, but lets `..%2F` through to your code. | `ConvertToOSSubPath` returns an error for a name that climbs out. A harmless `pets/../cat.png` still works. |
| **`..` in an archive** ("zip slip") | A zip or tar file can hold an entry called `../../home/me/.bashrc`. Unpacking it by joining each name onto a folder overwrites that file, and the attacker's commands run at the next login. | The same: the entry's name does not become an `OSSubPath`, so there is nothing to write to. |
| **A check that compares text** | `strings.HasPrefix(path, "/srv/uploads")` looks right, but `/srv/uploads-private/key` passes too. Even a correct check protects only the places that remember to make it. | There is no check to write or forget. `Join` takes only an `OSSubPath`, and having one means that it was checked. |
| **A symlink in the folder** | `uploads/pets` is a link to `/home/me`, left by a backup, an unpacked archive or another program. The name `pets/private.png` is harmless and passes every check of the text, but opens `/home/me/private.png`. | `Open` returns an error, as do the operations that write or remove. Relative links that stay in the folder still work. |
| **A symlink swapped in after the check** | The program looks for links, finds none, and opens the file. In between, an attacker who can write to the folder replaces part of the path by a link. |  The check is part of opening, so there is no in between. |
| **Special names on Windows** | `..\secret.png` gets past a check that looks for `../`. `C:secret.png` is relative to the current directory of drive C, not to your folder. `NUL` is a device, not a file. | `ConvertToOSSubPath` knows the rules of the system it runs on, and returns an error for all three. |
| **A relative folder** | The program is told to use `uploads`, which means a folder in the current directory. Started from elsewhere, or after a change of directory, it uses another folder with the same name. | An `OSPath` is always absolute. `ConvertToOSPath` refuses `uploads`; `ConvertFromWorkingDir` accepts it and settles, once, which folder it is. |
