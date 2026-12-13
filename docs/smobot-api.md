# Smobot API notes

Smobot publishes no API documentation. This is what smobotctl relies on, where
each fact comes from, and how sure we are. When a real device disagrees with
this page, the device wins and this page gets fixed.

Confidence: **verified** = observed on our own Smobot (2026-12-13, inactive,
not attached to a grill; reads only); **seen** = present in working
third-party client code or vendor material; **inferred** = somebody's
interpretation; **unknown** = nobody has worked it out.

Still unverified on our hardware: everything about an active cook, and the
setpoint write.

## Local API

HTTP on port 80, no TLS, no authentication. Anyone on the network can read and
write.

| Method | Path | Request | Response | Confidence |
|---|---|---|---|---|
| GET | `/ajax/smobot` | none | status JSON, below | verified |
| POST | `/ajax/setgrillset` | form-encoded `setpoint=<int>` | plain text `OK` | request verified in the device's own `index.js`; behavior seen |
| POST | `/ajax/get-networks` | form `reconnect=false` | `{"status","connected","network":"<ssid>","available":[{"id","title","signal","encryption"}]}`: the joined network and the last Wi-Fi scan | verified |
| POST | `/ajax/getConstants` | empty | `200`, `application/json`, empty body while inactive. Feeds a "SmoBoT Constants" list on the hidden settings page | verified (empty); content unknown |
| POST | `/ajax/connect` | form `network`, `password` | `{"connected","status","error"}` | in the device's `wifi.js`; **never called** |

Pages: `/` (status and setpoint), `/wifi` (scan and join), `/ipconfig` (DHCP or
static IP, netmask, gateway; commented out of the menu but served), `/update`
(firmware).

`smobotctl wifi` uses `get-networks` with `reconnect=false` and nothing else
on this list.

**Do not touch:** `/ajax/connect` and `get-networks` with `reconnect=true`
re-join or re-scan Wi-Fi; a POST to `/ipconfig` changes the device's address;
`/update` is a firmware updater and has not even been fetched, since on this
framework a request alone may start an update. Any of these can take the
device off the network until someone walks to it.

The firmware's web server is the Sming framework for ESP8266, and its UI is
plain jQuery. Having read all of its scripts (`index.js`, `wifi.js`,
`settings.js`), **the list above is the whole local API**. There is nothing
for: starting or stopping a cook, food probe alarms, ramp or timer programs,
PID tuning, manual damper control, units, firmware version, device name, or
serial.

### Status payload

```json
{"time":"00:00:00","grl":219,"fd1":141,"fd2":999,"err":6,"p":5,"i":25,"d":0,
 "dpr":30,"ld":0,"set":225,"ds":1,"sot":1,"kp":80,"ki":60,"kd":100,"flg":67}
```

Inactive (powered on, no cook running), from our device with no probes
plugged in:

```json
{"time":"00:00:00","grl":999,"fd1":999,"fd2":999,"err":999,"p":999,"i":999,"d":999,
 "dpr":999,"ld":1,"set":250,"ds":0,"sot":0,"kp":110,"ki":50,"kd":100,"flg":0}
```

| Field | smobotctl name | Meaning | Confidence |
|---|---|---|---|
| `grl` | `grill_temp` | grill (pit) probe | seen |
| `fd1`, `fd2` | `food1_temp`, `food2_temp` | food probes | seen |
| `set` | `setpoint` | target grill temperature; a stored value while inactive | seen |
| `ds` | `state` | 1 = active (controlling), 0 = inactive | inferred, consistent across samples |
| `err` | `control_error` | `set - grl`; the PID error term, not a fault code | seen |
| `dpr` | `damper_percent` | damper opening, 0-100 | seen |
| `ld` | `lid_open` | lid-open detection, 1/0. Reads 1 while inactive (verified), so smobotctl reports it only while active. The device's own UI looks for a `LID` key that the payload does not have, so its "LID OPEN" banner never shows | inferred |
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
- The device's own UI offers 100-800 in steps of 5 (verified: the input is
  `min="100" max="800" step="5"`, with no unit handling). One client clamps to
  180-600 to match the physical controls.

Hence `smobotctl setpoint set`: refuse while inactive, send, then read the
status back and compare.

### Transport

The device's HTTP server can be slow and erratic: 0.6 to 17 seconds per
response has been reported mid-cook, on firmware 4. Ours, inactive, answers in
about 0.3 seconds every time, and sends `Connection: close` itself. Clients
that work reliably use one request at a time, a new connection per request, a
30 second timeout, and one retry on timeout. smobotctl does the same, and
retries reads only. The device's own UI polls once a second, so a 10-15 second
poll is gentle by comparison.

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
