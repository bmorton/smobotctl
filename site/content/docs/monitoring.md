---
title: Metrics
description: "smobotctl serve polls the Smobot once and shares the reading: Prometheus metrics, JSON status, and a health check."
weight: 6
---

The Smobot answers one request at a time, so several things polling it
directly get in each other's way. `smobotctl serve` polls it once on an
interval and shares the latest reading with anyone who asks.

```sh
smobotctl serve --interval 30s
```

| Path | Serves |
|---|---|
| `/metrics` | the reading in Prometheus text format |
| `/status` | the same JSON as `smobotctl -o json status` |
| `/healthz` | 200 while the last poll succeeded, 503 otherwise |

```console
$ curl -s localhost:9464/metrics | grep smobot_grill
smobot_grill_temperature{host="192.168.1.50",unit="f"} 229
```

## Reaching it from another machine

It listens on `127.0.0.1:9464` unless told otherwise. To let Prometheus
or Home Assistant on another machine reach it:

```sh
smobotctl serve --listen 0.0.0.0:9464
```

{{< callout type="warning" >}}
There is no authentication, the same as the device itself. It is
read-only, but anyone who can reach the port can see the readings.
{{< /callout >}}

A scrape job for Prometheus:

```yaml
scrape_configs:
  - job_name: smobot
    static_configs:
      - targets: ["grill-pi.local:9464"]
```

## What is and is not exported

- A reading the device is not reporting is left out, not exported as
  zero. An unplugged probe has no series.
- No temperatures are exported while the device is unreachable, so a
  stale number is never taken for a live one.
- The `unit` label says which unit smobotctl assumed.

`curl -s localhost:9464/metrics` shows every metric with its help text.
