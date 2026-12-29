# One Harmattan for a team

Give a team one page to check records on, with sign-in, roles and history. Use invented patients only.

The quickest way is one of the ready setups in [Install and deploy](install.md#on-a-linux-server): a server script, Docker Compose, Kubernetes or a cloud button. To do it by hand:
```bash
mkdir -m 700 /srv/harmattan
harmattan users add amina --role manager --data /srv/harmattan
harmattan serve --shared /srv/harmattan --listen 0.0.0.0:4880 --page-host harmattan.example.org --tls-cert cert.pem --tls-key key.pem
```
If a proxy in front already provides HTTPS, use `--plain-http` in place of the two TLS options.

| Role | Can |
|---|---|
| `checker` | Check records, read rules and situations |
| `manager` | The same, and see history and counts, and clear counts |

- Passwords are made for you and shown once. Lost one? Remove the user and add them again.
- `harmattan users role amina --role checker --data ...` and `harmattan users remove amina --data ...` work at once, without a restart.
- The browser remembers the sign-in until it is closed. There is no sign-out button.
- One request can hold 5 MB or 5,000 records. Two checks run at a time; the others wait a few seconds.
- `harmattan history --data ...`, or "Who did what" on the page, shows the history. If history cannot be written, checks stop.

## Backup
```bash
harmattan backup backup.tar.gz --data /srv/harmattan
harmattan restore backup.tar.gz --data /srv/harmattan-new
```
It holds names and password hashes. Keep it private, and try a restore before you need one. Rule packs are not in it; keep those files yourself.

The [server script](install.md#look-after-a-team-page) makes one every night and before each update.

## What it does not do
Password reset, single sign-on, or two servers sharing one folder. Anyone who can write to the folder can change the history, so protect the server as you would any other.
