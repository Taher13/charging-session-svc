# charging-session-svc

> **Fictional service.** This repository is part of a security remediation demo. The company, vehicles, VINs (WMI `ZZZ`), people and secrets in it are all synthetic.

Tracks DC fast-charging sessions for the fleet: which vehicle is plugged into which station connector, energy delivered, and state of charge. Also serves the charge-controller diagnostic logs uploaded by vehicles.

Owner: Charging Platform (`#charging-platform`). Go 1.22, `net/http` + chi, in-memory store.

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/healthz` | Liveness |
| GET | `/v1/stations` | Charging stations |
| GET | `/v1/sessions?vin=` | Sessions, optionally for one vehicle |
| POST | `/v1/sessions` | Start a session `{vin, station_id, connector, soc_pct}` |
| GET | `/v1/sessions/{id}` | One session |
| POST | `/v1/sessions/{id}/stop` | Stop a session `{energy_kwh, end_soc_pct}` |
| GET | `/v1/vehicles/{vin}/logs` | Diagnostic log files for a vehicle |
| GET | `/v1/vehicles/{vin}/logs/{name}` | Download one diagnostic log |

## Development

```sh
make run      # serves on :8081 (ADDR, LOG_DIR override)
make test
make lint
make docker
make sec-evidence   # security fix evidence, see security-remediation
```

```sh
curl http://localhost:8081/v1/vehicles/ZZZEV1A27RA000101/logs
curl http://localhost:8081/v1/vehicles/ZZZEV1A27RA000101/logs/bms.log
```
