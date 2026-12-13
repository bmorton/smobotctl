# Security Policy

## Supported versions

While the project is pre-1.0, only the latest released minor version receives
security fixes.

## Reporting a vulnerability

**Please do not report security vulnerabilities through public GitHub issues,
discussions, or pull requests.**

Instead, report them privately using GitHub's
[private vulnerability reporting](https://github.com/bmorton/smobotctl/security/advisories/new)
feature ("Report a vulnerability" under the repository's **Security** tab).

Please include as much of the following as you can:

- The type of issue (e.g. command injection, credential exposure, unsafe file
  handling).
- Affected versions and platform.
- Step-by-step reproduction instructions and, if possible, a proof of concept.
- The impact of the issue and how an attacker might exploit it.

## Scope

smobotctl is a client for a device whose local HTTP API has no authentication
or encryption: anyone on the same network can read and change it, with or
without smobotctl. That is a property of the Smobot, not a vulnerability in
this project. Keep the device on a network you trust.

## Disclosure process

1. We will acknowledge receipt of your report within **3 business days**.
2. We will investigate and provide an initial assessment within **10 business
   days**.
3. We will work with you on a fix and a coordinated disclosure timeline,
   crediting you unless you prefer to remain anonymous.
4. Fixes are released and a security advisory is published once a patch is
   available.
