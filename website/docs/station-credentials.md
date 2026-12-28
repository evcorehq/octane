---
title: Station Credentials
description: Run OCTANE against a CSMS that wants a password, a client certificate, a token in the URL or its own station identity.
---

# Station Credentials

Most stories do not say how the station signs in. OCTANE then connects without
credentials, and a CSMS that wants them answers `401`. Tell OCTANE how your CSMS knows its
stations, and every story can run.

## Find your case

| Your CSMS wants | Set |
|---|---|
| Nothing, or only a station identity that it knows | `--station-id`, when it is not `CP01` |
| A password, without TLS (security profile 1) | `--security-profile 1` and `OCTANE_STATION_PASSWORD` |
| A password, with TLS (security profile 2) | `--security-profile 2` and `OCTANE_STATION_PASSWORD` |
| A client certificate (security profile 3) | `--security-profile 3`, `--station-cert-file` and `--station-key-file` |
| A token in the URL | `{token}` in the URL, and `OCTANE_STATION_TOKEN` |
| A VPN or a private mobile network | Nothing. Run OCTANE inside that network |

## A password

```bash
export OCTANE_STATION_PASSWORD='the password of the station'

octane run scenarios/v201 \
  --csms-endpoint wss://csms.example.org/ocpp \
  --security-profile 2 \
  --station-id EVSE-0042
```

The user name is the identity of the station, as OCPP says. The password has one of two
forms:

| You write | A station with OCPP 1.6 sends | A station with OCPP 2.0.1 or 2.1 sends |
|---|---|---|
| 32 to 40 hexadecimal digits, as in the key `AuthorizationKey` | the 16 to 20 bytes | the digits |
| Text of 16 to 64 characters: letters, digits and `*-_=:+\|@.` | the text, when it has at most 20 characters | the text |

There is no flag for the password, because other users of the machine can read the flags of a
program. Do not write it into the URL either: the stories that connect *without* a password
would send it.

## A client certificate

```bash
octane run scenarios/v201 \
  --csms-endpoint wss://csms.example.org/ocpp \
  --security-profile 3 \
  --station-cert-file station.pem \
  --station-key-file station.key
```

If the certificate of your CSMS comes from a private CA, add `--csms-ca-file`.

## A token in the URL

Some CSMSs know a station by a secret part of its URL. Write `{token}` in its place:

```bash
export OCTANE_STATION_TOKEN='the token of the station'

octane run scenarios/v16 --csms-endpoint 'wss://csms.example.org/OCPP16/acme/{token}'
octane run scenarios/v16 --csms-endpoint 'wss://csms.example.org/ocpp?auth={token}'
```

The station connects to `.../OCPP16/acme/<token>/CP01` and `.../ocpp/CP01?auth=<token>`. OCPP
does not define such a token. You can use it together with a security profile.

## In a connection profile

```yaml title="connections/my-csms.yaml"
csmsEndpoint: wss://csms.example.org/ocpp
securityProfile: 2
stationId: EVSE-0042
stationPasswordEnv: MY_CSMS_STATION_PASSWORD
```

`stationPasswordEnv` and `stationTokenEnv` name an environment variable. The file never holds a
secret. The [GitHub Action](./operations/ci-integration.md) has the inputs `security-profile` and
`station-id`.

## What does not change

- **A story that names a security profile keeps it.** The stories about a wrong password, a
  missing password or another profile test the same as before.
- **Reports and logs do not show the password or the token.** OCTANE writes `***`.
- **The stations of a [fleet](./reference/cli.md#octane-run)** connect without a password.

A story that changes the password of the station leaves the new password in your CSMS. A
[control adapter](./test-your-csms/index.mdx) sets the first one again before each story.
Without an adapter, set it again by hand when the stories after it fail with `401`.

`octane adapter check` takes the same settings, so you can check an adapter for such a CSMS
too.

## If it does not work

| You see | Do this |
|---|---|
| `status 401` | The identity or the password is wrong, or the CSMS does not know the station. Compare both with the CSMS. |
| `needs a station password` | Set `OCTANE_STATION_PASSWORD` in the same shell. |
| `has no TLS, but the address is a wss URL` | Use `--security-profile 2`. |
| `needs a wss URL` | Security profiles 2 and 3 use TLS: start the URL with `wss://`. |
| `the URL has a user` | Move the password from the URL to `OCTANE_STATION_PASSWORD`. |
| `the URL has {token}` | Set `OCTANE_STATION_TOKEN` in the same shell. |

## Next

- **[Set the URLs](./set-the-urls.mdx)** — the other addresses of a run.
- **[Connection profiles](./concepts/profiles.md)** — every field.
