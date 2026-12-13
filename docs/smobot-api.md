# Smobot API notes

Smobot publishes no API documentation. This is what smobotctl relies on, where
each fact comes from, and how sure we are. Nothing here has been confirmed on
our own hardware yet (see [PLAN.md](./PLAN.md), phase 2); when a real device
disagrees with this page, the device wins and this page gets fixed.

Confidence: **seen** = present in working third-party client code or vendor
material; **inferred** = somebody's interpretation; **unknown** = nobody has
worked it out.

## Local API

HTTP on port 80, no TLS, no authentication. Anyone on the network can read and
write.

| Method | Path | Request | Response | Confidence |
|---|---|---|---|---|
| GET | `/ajax/smobot` | none | status JSON, below | seen |
| POST | `/ajax/setgrillset` | form-encoded `setpoint=<int>` | plain text `OK` | seen |
| GET | `/` | none | the device's own web UI (temps, setpoint, Wi-Fi tab) | seen; the requests behind the Wi-Fi tab are unknown |

These are the only two endpoints any known client uses. Nothing has been found
for: starting or stopping a cook, food probe alarms, ramp or timer programs,
PID tuning, manual damper control, units, firmware version, device name or
serial, Wi-Fi setup. The device's web UI is the place to look for more:
`curl http://<device>/` and read its JavaScript.

### Status payload

```json
{"time":"00:00:00","grl":219,"fd1":141,"fd2":999,"err":6,"p":5,"i":25,"d":0,
 "dpr":30,"ld":0,"set":225,"ds":1,"sot":1,"kp":80,"ki":60,"kd":100,"flg":67}
```

Inactive (powered on, no cook running):

```json
{"time":"00:00:00","grl":22,"fd1":999,"fd2":999,"err":999,"p":999,"i":999,"d":999,
 "dpr":999,"ld":1,"set":220,"ds":0,"sot":0,"kp":110,"ki":50,"kd":100,"flg":0}
```

| Field | smobotctl name | Meaning | Confidence |
|---|---|---|---|
| `grl` | `grill_temp` | grill (pit) probe | seen |
| `fd1`, `fd2` | `food1_temp`, `food2_temp` | food probes | seen |
| `set` | `setpoint` | target grill temperature; a stored value while inactive | seen |
| `ds` | `state` | 1 = active (controlling), 0 = inactive | inferred, consistent across samples |
| `err` | `control_error` | `set - grl`; the PID error term, not a fault code | seen |
| `dpr` | `damper_percent` | damper opening, 0-100 | seen |
| `ld` | `lid_open` | lid-open detection, 1/0. Reads 1 in an inactive sample, so smobotctl reports it only while active. One client also reads a `LID` key | inferred |
| `p`, `i`, `d` | `pid.p`, `pid.i`, `pid.d` | live PID term outputs; scaling unknown. (One integration labels `d` "damper mode"; the PID reading fits the samples better.) | inferred |
| `kp`, `ki`, `kd` | `pid.kp`, `pid.ki`, `pid.kd` | PID gains; scaling unknown | inferred |
| `time` | `cook_time` | `HH:MM:SS` device timer. `00:00:00` in every sample, including mid-cook | format seen; meaning unknown |
| `sot` | (raw only) | 0 inactive, 1 active in the two samples | unknown |
| `flg` | (raw only) | bitfield; 0 inactive, 67 active | unknown |

- **999 is "not reported"**: an unplugged probe, or `err`/`p`/`i`/`d`/`dpr`
  while inactive. smobotctl turns it into `null`.
- **Numbers may arrive as strings** on some firmware. smobotctl accepts both.
- **Units are not reported.** Values are in whatever unit the controller is
  set to on its own buttons. A Celsius user sees `grl:18, set:80`. Nothing in
  the payload says which, so smobotctl has to be told (`--units`).

### Setpoint

- The body must be form-encoded. A JSON body gets `OK` and is ignored.
- The response is `OK` no matter what: also when the value was out of range
  and coerced, and when the write was ignored.
- Writes are only honored while active (`ds=1`).
- The device's own UI offers 100-800 in steps of 5, apparently regardless of
  unit. One client clamps to 180-600 to match the physical controls.

Hence `smobotctl setpoint set`: refuse while inactive, send, then read the
status back and compare.

### Transport

The device's HTTP server is slow and erratic: 0.6 to 17 seconds per response
has been observed, on firmware 4. Clients that work reliably use one request
at a time, a new connection per request (no keep-alive), a 30 second timeout
and one retry on timeout. smobotctl does the same, and retries reads only.

### Discovery

- DHCP hostname `SMOBOT*`, MAC prefix `AC:0B:FB`. seen
- No mDNS or SSDP. smobotctl scans subnets for port 80 and asks each web
  server for `/ajax/smobot`.
- In setup (AP) mode the device is at `192.168.4.1` on its own "SMOBOT WiFi"
  network, 2.4 GHz only. Its menu shows the IP once it has joined a network.

## Cloud API (mySMOBOT)

Not used by smobotctl. Recorded for the cloud decision in [PLAN.md](./PLAN.md).

Base `https://mysmobot.com/secureapi/`. A Grails app; unauthenticated calls
get `401`.

| Method | Path | Request | Response | Confidence |
|---|---|---|---|---|
| POST | `login` | JSON `{"username","password"}` | `{"username","roles","access_token"}`; send the token as `X-Auth-Token` | seen (vendor PDF, PyPI client) |
| GET | `accounts/me` | none | account, with `smobots: [{"id"}]` and `alertEndpoints`. The vendor's own example response includes the account's password hash | seen |
| GET | `smobot/current/{id}.json` (also `current/{id}`) | none | `damperMode`, `damperStatus`, `food1Temp`, `food2Temp`, `grillTemp`, `setPoint`, `lastUpdated` (ms), `grillAlarmDelta`, `food1Alarm`, `food2Alarm`, `food1AlarmEnabled`, `food2AlarmEnabled`, `grillAlarmEnabled`, `online` | seen (vendor PDF) |
| POST | `smobot/setpoint` | JSON `{"smobot":"<id>","setpoint":"<int>"}` | `{"result":"OK"}` | seen |
| POST | `smobot/setallalerts` | food and grill alarm temperatures and enable flags | unknown | path seen in the Android app; body inferred |
| GET | `currentGraph/{id}` | unknown | time series for the current cook | path seen; rest unknown |
| POST | `alertendpoints/registerDevice` | push token | unknown | path seen |

The website (session login, not this API) also has cook naming and notes, an
archive and export of past cooks, and firmware updates.

### What only the cloud has

| | Local | Cloud |
|---|---|---|
| Live temperatures, damper, setpoint | yes | yes |
| Lid, PID terms and gains | yes | not seen |
| Change setpoint | yes, while active | yes |
| Food and grill alarms with push notifications | no | yes |
| Cook graph and history | no | yes |
| Works away from home | no (VPN aside) | yes |
| Works without internet or vendor servers | yes | no |

## Sources

- The vendor's "mySMOBOT API" PDF, as shipped in
  [eavanvalkenburg/smobot](https://github.com/eavanvalkenburg/smobot) (`docs/`).
- [robertegardner/smobot-ha](https://github.com/robertegardner/smobot-ha): the
  most careful local client; setpoint encoding, transport quirks, `err`.
- [carlsonbj2/smobot](https://github.com/carlsonbj2/smobot) and
  [carlsonbj2/ha-smobot](https://github.com/carlsonbj2/ha-smobot): `ds`, the
  always-`OK` setpoint, the Celsius caveat, discovery matchers.
- [cthloconnor/smobot-home-assistant](https://github.com/cthloconnor/smobot-home-assistant):
  sentinel handling, string-typed numbers.
- [smobot-api on PyPI](https://pypi.org/project/smobot-api/): a working cloud
  client.
- [The Naked Whiz review](https://nakedwhiz.com/productreviews/SMOBOT/smobot-4.htm):
  the device web UI, AP mode.
