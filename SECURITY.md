# Security Policy

## Reporting a Vulnerability

Do not open a public issue for anything you believe is exploitable — such as an
authentication bypass, remote code execution, injection, secret or credential
exposure, or privilege escalation. A public report gives attackers a head start
against every Mikrozia deployment.

Instead, use GitHub's private vulnerability reporting: open the **Security** tab
on [EchoDev7/Mikrozia](https://github.com/EchoDev7/Mikrozia/security) and click
**Report a vulnerability**. Include the affected Mikrozia image tag,
reproduction steps, and the impact you observed. You will receive replies
directly in the private advisory thread.

For non-sensitive questions or general support, you can also reach us via our
official Telegram bot: [@mikrozia_bot](https://t.me/mikrozia_bot).

There is no bug-bounty program. Security fixes ship in the next versioned
Mikrozia container image, and advisories are published after a fixed release is
available.

## Supported Versions

Only the latest versioned Mikrozia release (`echodev7/mikrozia:v<major>.<minor>.<patch>-mikrozia`)
receives security fixes. Before reporting a security issue, update your RouterOS
container to the latest release image (reusing your persistent `MIKROZIA_DATA`
and `MIKROZIA_CERT` mounts) and confirm whether the problem still reproduces.
