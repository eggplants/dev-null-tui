# `dn`: A terminal client for [dev-null.sh](https://dev-null.sh)

[![Go Reference](
  <https://pkg.go.dev/badge/github.com/eggplants/dev-null-tui.svg>
)](
  <https://pkg.go.dev/github.com/eggplants/dev-null-tui>
) [![ci](
  <https://github.com/eggplants/dev-null-tui/actions/workflows/ci.yml/badge.svg>
)](
  <https://github.com/eggplants/dev-null-tui/actions/workflows/ci.yml>
) [![release](
  <https://github.com/eggplants/dev-null-tui/actions/workflows/release.yml/badge.svg>
)](
  <https://github.com/eggplants/dev-null-tui/actions/workflows/release.yml>
) [![OpenAPI](
  <https://img.shields.io/badge/OpenAPI-docs-6BA539?logo=openapiinitiative&logoColor=white>
)](
  <https://egpl.dev/dev-null-tui/openapi/>
) [![dev-null.sh](
  <https://img.shields.io/badge/dev--null.sh-%40eggplants-black>
)](
  <https://dev-null.sh/@eggplants>
)

<img width="1393" height="827" alt="image" src="https://github.com/user-attachments/assets/e6290f4d-56ab-4120-a23d-0d80acd63ed9" />

https://github.com/user-attachments/assets/f44e8bf3-aa9e-4f31-9abc-a0167c4f7756

## Install

```sh
# via the install script (checks the download against the release's checksums)
curl -fsSL https://raw.githubusercontent.com/eggplants/dev-null-tui/master/install.sh | sh

# via mise
mise use -g github:eggplants/dev-null-tui

# via go
go install github.com/eggplants/dev-null-tui/cmd/dn@latest

# via docker
docker run --rm -it -v ~/.config/devnull-tui:/root/.config/devnull-tui:ro ghcr.io/eggplants/dev-null-tui
```

## Usage

```sh
# approve this TUI's SSH key on the web
dn login
dn l

# check
dn whoami
dn w

# open the TUI
dn
```

### Committing from the shell

`dn commit` / `dn c` signs and pushes the commit with an Ed25519 or RSA key from your SSH agent or `~/.ssh`.

```sh
# post
dn commit 'Hello world!'

# reply
dn commit -r 0be0130 'Agreed!'

# with image (JPEG/PNG/WebP, up to 10MB, 3 files)
dn commit --image shipped.png --image demo.webp 'Shipped!'
git log -1 --format=%s | dn commit
```

### Signing in

`dn` signs in the same way the /dev/null mobile app does. `login` creates an ed25519 key in `~/.config/devnull-tui/`
(or uses the one you pass with `-key`) and opens `https://dev-null.sh/mobile/authorize` in your browser. Once you
approve it there, the browser sends a one-time code back through a `devnull://` link and `dn` redeems it. From then on,
every request is signed with that key ([SSHSIG](https://github.com/openssh/openssh-portable/blob/master/PROTOCOL.sshsig),
namespace `devnull-api`).

To revoke it, go to `g s` → Devices, or [`Settings → Devices`](https://dev-null.sh/settings/devices) on the web.

On Linux, `login` registers `dn` as the desktop's handler for `devnull://` links. If you move the binary, run `login` again.

### Keys

The keys are the web's where it has them. The status bar shows the ones that work on what is selected, and `?` all of
them.

| Key | Action |
| --- | --- |
| `j` `k` `↓` `↑` | Next / previous (scrolls through long commits) |
| `gg` `G` | First / last |
| `^d` `^u` | Page down / up |
| `1`–`7` `Tab` | Following, Latest, Trending, Notifications, Starred, Profile, Remotes |
| `g` then `l`/`f` `a` `e` `n` `*` `p` `m` `s` | Following, Latest, Trending, Notifications, Starred, Profile, Remotes, Settings, as on the web (`g b` is Starred too) |
| `g` then `t` | Hot topics: `⏎` opens one's commits under its recap |
| `g` then `u` | Guilds you joined, with the commits you missed, and all of them with `T`: `f` searches them, `n` creates one |
| `g` then `q` | Your scheduled commits: `⏎` commits one now, `D` cancels it |
| `g` then `w` | Who to follow: `f` follows, `x` says not interested, `R` suggests others |
| `/` `^k` | Search commits and people, or go to an `@username`, a profile's or commit's link, or a hash on screen |
| `⏎` `l` (or click it again) | Open the thread; on the open commit, reply |
| `Esc` `h` `⌫` | Back; `Esc` at a tab's top quits |
| `c` | New commit |
| `r` / `q` | Reply / quote |
| `o` | Show / hide the replies under a commit |
| `s` | Star |
| `S` | List who starred it |
| `P` | Give a pastel (in pastéis mode) |
| `u` | Open the author's profile |
| `@` | Open the profile of someone it mentions, even after they renamed |
| `y` | Copy the link (over SSH too, with OSC 52) |
| `m` | Send it to someone in Remotes |
| `w` | Open in the browser |
| `i` | View the images |
| `v` | Vote on its poll |
| `t` | Translate it into your language (set on the web), and back |
| `p` | Pin your commit to your profile, or unpin it (on a guild's board, its moderator pins it to the board) |
| `D` | Delete your commit |
| `U` | Undo the delete, for 30 seconds |
| `!` | Report a commit |
| `F` / `M` / `B` | Follow / mute / block (on a profile; organizations can be followed, and `C` claims one's page) |
| `T` | Next tab of a profile (commits, replies, followers, following, orgs), an organization (commits, mentions) or a search (commits, people) |
| `f` / `e` | Filter notifications by kind / list everyone in a group |
| `R` | Refresh |
| `?` | Help |
| `Q` `^c` | Quit |

In Remotes:

| Key | Action |
| --- | --- |
| `n` / `N` | Push to someone new / start an org |
| `⏎` | Open the remote or org |
| `S` / `m` / `p` | Stash / mute / pin it in the inbox (`a` / `x` accept or drop a request) |
| `f` / `F` | Show only the remotes with a name or @handle / all of them again |
| `c` `⏎` / `r` | Push a message / reply to the selected one |
| `e` / `p` | React to the message / pin it |
| `P` | Ping them |
| `M` | The org's members: `+` adds people, `m` makes one a maintainer or a contributor, `D` takes them out, `E` renames the org, `L` leaves it |

On a guild's board:

| Key | Action |
| --- | --- |
| `c` | Post to the board, which keeps the commit off your profile and the general logs |
| `J` / `M` | Join or leave the guild / mute or unmute it |
| `e` | Its members, the moderator first |
| `p` | Pin a commit to the board, or unpin it, as its moderator |
| `E` / `X` | Edit the guild's name, description and emoji, as its moderator / report it to the admins |

Guilds are a preview that dev-null.sh shows only some accounts for now. For the others, `g u` says they aren't available.

In the composer:

| Key | Action |
| --- | --- |
| `^s` `^⏎` | Commit (`^⏎` where the terminal tells it from `⏎`) |
| `Esc` | Close; a new commit's text is kept as a draft for the next `c` |
| `^e` | Write it in `$VISUAL` or `$EDITOR` |
| `^p` | Preview, as the server would keep it (emoji shortcodes and all) |
| `Tab` | Complete the `@mention` being typed, as the web suggests it, or a `#number` into the link of that /dev/null issue |
| `^o` | Attach an image (`Tab` completes the path); pasting or dropping an image file attaches it too |
| `^v` | Attach the image on the clipboard |
| `^r` | Drop the last image |
| `^g` | Describe an image (its alt text) |
| `^n` | Choose who else a reply goes to, of the people its commit was addressed to (all of them, unless you take some off) |
| `Alt+a` | Post as one of the organizations you are a member of, by its `@handle` (empty posts as you) |
| `/bug ` `/feature ` | At the start of a new commit, open it as a public bug report or feature request on GitHub instead, as on the web |
| `^l` | Ask a poll with a new commit |
| `^t` | Commit it later: `+2h`, `18:30`, `tomorrow 9:00` or `2026-11-12 09:00` |

### Settings

`g s` in the TUI picks your color, turns pastéis mode on or off, picks the language `t` translates into and whether
commits are translated by themselves, sets your timezone, says you're live on your stream, turns Remotes on or off and says who can push to you, opens the terms and accepts them when they changed, takes your profile from
GitHub again, lists who you mute and block, lists your timeouts and bans, and lists the devices that sign in as you, to revoke one. The theme follows the terminal's background unless you pick one.

It also switches the settings below, which take effect at once (`graphics` from the next start) and are kept in
`settings.json` next to the config. You can edit that file too; environment variables override it:

| Setting | Environment | Default | |
| --- | --- | --- | --- |
| `theme` | `DN_THEME` | `auto` | `auto`, `dark` or `light` |
| `graphics` | `DN_GRAPHICS` | `auto` | `auto`, `kitty`, `sixel` or `none` |
| `poll_interval` | `DN_POLL_INTERVAL` | `30s` | How often new commits and notifications are checked for, 10s to 10m |
| `mouse` | `DN_MOUSE` | `true` | |
| `inline_images` | `DN_INLINE_IMAGES` | `true` | Show commits' images in the lists, in pixels with kitty graphics or sixel and else in half blocks, and avatars, which are initials without pixels |

In tmux, images reach a kitty, Ghostty or WezTerm outside it once tmux lets them through with
`set -g allow-passthrough on`.

## Limitations

The TUI can do whatever the [signed API](https://github.com/dev-null-sh/dev-null.sh/blob/production/KNOWLEDGE_BASE.md#signed-api-and-devices) can.

Features that only the web and the apps have are out of reach for now:
- calls
- recording voice notes (`w` plays one in the browser)

And the `devnull://` handler only gets registered on Linux.

## License

[MIT](LICENSE)
