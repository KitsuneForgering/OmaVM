# Usage reference

```bash
bin/omavm create --name radic --kind box --image fedora:latest
bin/omavm start radic
bin/omavm exec radic -- go test ./...
bin/omavm status radic
bin/omavm stop radic
bin/omavm rm radic

bin/omavm create --name kernels --kind machine --image /path/to/install.iso
bin/omavm start kernels
bin/omavm status kernels
bin/omavm pause kernels
bin/omavm resume kernels
bin/omavm restart kernels
bin/omavm integration kernels
bin/omavm settings kernels --description "Kernel lab" --cpus 4 --memory-mib 4096
bin/omavm settings kernels --shared-path "$HOME/Projects" --shared-read-only
bin/omavm ssh kernels                       # a shell in the guest
bin/omavm exec kernels -- uname -r          # one command, no prompts
```

`ssh` and `exec` reach a Machine over a local host↔guest channel (vsock),
with no guest networking. The guest needs systemd 256 or newer with sshd
installed; you log in with your own user name (`--user` to change it) and
the guest's key is remembered on first use. The channel is on by default,
and **any program on this computer can reach it, Boxes included**: only the
guest's login protects it. Turn it off per Machine with
`omavm settings NAME --ssh=false` (or in Settings), then restart the Machine.

Machines expose the folder to the guest as the virtiofs tag `omavm-share`;
inside a Linux guest, mount it with `mount -t virtiofs omavm-share /mnt/omavm-share`.

The shared clipboard can be limited to one way (Settings, or
`omavm settings NAME --clipboard-direction to-host|to-guest|both`): for
example, a guest that may hand text to you but must never see what you
copy. It applies the next time the Machine's window opens.

A Machine's Settings ("Working with the guest") and `omavm integration NAME`
say, for the clipboard and the shared folder, whether each one works, as
checked on the guest side, or what is missing: `spice-vdagent` for the
clipboard, the mount above for the folder (checked through
`qemu-guest-agent`), or a restart. A setting being on is never reported as
working by itself.

`list` and `status` accept `--json` (in any position, e.g. both
`omavm list --json` and `omavm status radic --json` work) for
structured output aimed at agents, scripts, and the [Quickshell bar
widget](../README.md#omarchy-desktop-shell-quickshell-bar-widget). `omavm list --status --json` adds every environment's
current state (and, for Machines, whether guest tools answer) in one
call, asking the container engine once for all Boxes; the GUI refreshes
with it. The JSON shapes are covered by golden files in
`cmd/omavm/testdata`: changing them is a deliberate, visible diff.

## Exit codes

A failed command says what to do next through its exit code, so scripts
and agents don't have to parse the message:

| Code | Meaning | What the caller should do |
|---|---|---|
| 0 | success | — |
| 1 | the system or a backend failed | look at the message; retrying may help |
| 2 | invalid request (arguments, name, values out of range) | fix the request |
| 3 | no environment by that name | create it, or check `omavm list` |
| 4 | an environment by that name already exists | pick another name |
| 5 | not available for this kind of environment or on this computer | don't retry |
| 6 | another operation on that environment is running | wait and retry |

`omavm exec` and `omavm ssh` exit with the code of the command they ran
(`omavm exec box -- go test ./...` fails the way `go test` did); codes
2–6 still mean omavm itself refused. Ctrl+C during `snapshot create` is
honored after the snapshot is saved, and exits 128 plus the signal number
(130). With `--json`, a failure also prints
`{"error": {"code": "not_found", "message": "…"}}` on stdout; `code` is one
of `failed`, `invalid_input`, `not_found`, `already_exists`, `unsupported`,
`busy`. The message stays on stderr as well.
