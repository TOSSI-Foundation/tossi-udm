<!-- SPDX-FileCopyrightText: 2026 TOSSI Foundation -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

<p align="center">
  <img src="docs/images/tossi_logo.webp" width="96" alt="TOSSI logo">
</p>

<h1 align="center">TOSSI Core UDM</h1>

<p align="center">
  The Unified Data Management function of TOSSI Core, the 5G standalone core of the TOSSI Foundation.
</p>

<p align="center">
  <a href="https://tossi.org/docs/"><b>Documentation</b></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/TOSSI-Foundation/TOSSI-CORE">TOSSI Core</a>
  &nbsp;·&nbsp;
  <a href="#build-from-source">Build from source</a>
</p>

## Overview

The UDM is the front end to subscriber data. It generates the authentication vectors that the AUSF uses, gives the
AMF and SMF the subscription data of a UE, and records which AMF and SMF serve each UE. The subscriber data itself is
stored in the UDR.

TOSSI Core UDM is based on the SD-Core UDM (Open Networking Foundation), which is derived from free5GC. It runs as one
of the network functions of [TOSSI Core](https://github.com/TOSSI-Foundation/TOSSI-CORE). It registers with the NRF,
and takes its PLMN settings from TOSSI NMS.

| Item | Value |
|---|---|
| Version | 3.1.2 (see `VERSION`) |
| Go module | `github.com/TOSSI-Foundation/tossi-udm` |
| Container image | `tossi/udm:<version>` |
| Configuration | a YAML file (`udm -cfg <file>`) and settings polled from TOSSI NMS |
| Licence | Apache-2.0 |

## Features

| Feature | Description |
|---|---|
| UE authentication | Nudm_UEAuthentication: generates authentication vectors with Milenage from the subscriber's keys in the UDR. |
| SUCI de-concealment | Recovers the SUPI from a SUCI with protection scheme Profile A (X25519) or Profile B (P-256), using the home network keys in the configuration. |
| Subscriber data | Nudm_SubscriberDataManagement: access and mobility, session management and other subscription data, and subscriptions to data changes. |
| UE context | Nudm_UEContextManagement: registration of the serving AMF and SMF of a UE. |
| Other services | Nudm_EventExposure and Nudm_ParameterProvision. |
| NRF cache | Optional cache of NRF discovery results. |
| Network configuration | Polls TOSSI NMS every 5 seconds for the PLMNs it serves. |
| Observability | Prometheus metrics. |

## What TOSSI adds

These changes are in the git history of this repository, on top of the upstream code.

| Change | Description |
|---|---|
| NF load | With `enableNfLoadReport`, each NRF heartbeat carries the UDM's CPU load as a percentage of `nfLoadCpus` (or of the container's CPU limit). |
| Log lines | Structured key and value log lines, a start line with version and build, a ready line, and a status line with the number of UE contexts. `TOSSI_STATUS_INTERVAL` sets how often it is written (default 1 minute, 0 turns it off). |
| Shared libraries | Uses [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) for OpenAPI models, Milenage, NRF cache and logging, in place of the separate upstream libraries. |

## Interfaces

| Interface | Service or protocol | Notes |
|---|---|---|
| SBI | `nudm-ueau`, `nudm-sdm`, `nudm-uecm`, `nudm-ee`, `nudm-pp` | Address, port and scheme in `sbi`. |
| SBI (consumer) | NRF, UDR | The NRF at `nrfUri`. |
| Metrics | Prometheus `/metrics` | Port 8080. |

## Configuration

The UDM is started with a configuration file:

```sh
udm -cfg <udm_config_file.yaml>
```

An example file is `factory/udmcfg.yaml`. The main settings are under `configuration`:

| Key | Use |
|---|---|
| `udmName` | The name of this UDM. |
| `sbi` | Scheme, register and bind addresses, port and TLS files of the SBI server. |
| `serviceList` | The SBI services this UDM offers. |
| `nrfUri` | The NRF. |
| `keys` | Home network key pairs for SUCI Profile A and Profile B. |
| `enableNrfCaching`, `nrfCacheEvictionInterval` | Cache of NRF discovery results. |
| `webuiUri` | The TOSSI NMS address, with `http://` or `https://`. Default `http://webui:5001`. |
| `enableNfLoadReport`, `nfLoadCpus` | Load in the NRF heartbeat. Optional. |

If TOSSI NMS is served over HTTPS with a private certificate authority, install that CA certificate in the UDM's
trust store.

## Build from source

The module needs [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) next to it, because `go.mod` replaces
`github.com/TOSSI-Foundation/Tossi-libs` with `../tossi-libs`. Go 1.26 or later is required.

```sh
git clone https://github.com/TOSSI-Foundation/tossi-libs.git
git clone https://github.com/TOSSI-Foundation/tossi-udm.git
cd tossi-udm

make build          # bin/udm
make test-local     # unit tests
make help           # all targets
```

To stamp the version in the start line, pass it to the linker:

```sh
make build TOSSI_LDFLAGS="-X github.com/TOSSI-Foundation/Tossi-libs/util/logger.version=$(cat VERSION)"
```

The container image is built from the `Dockerfile`. tossi-libs is a second build context:

```sh
docker build --build-context tossilibs=../tossi-libs -t tossi/udm:$(cat VERSION) .
```

Set `--build-arg DEBUG_TOOLS=true` to add debugging tools to the image.

## Project layout

```text
udm.go                     entry point
ueauthentication/          Nudm_UEAuthentication API
subscriberdatamanagement/  Nudm_SubscriberDataManagement API
uecontextmanagement/       Nudm_UEContextManagement API
eventexposure/             Nudm_EventExposure API
parameterprovision/        Nudm_ParameterProvision API
httpcallback/              data change notifications
subscribecallback/         NRF notifications
producer/                  service logic behind the APIs
consumer/                  NRF client
context/                   UDM and UE contexts
suci/                      SUCI to SUPI
nfregistration/            NRF registration, heartbeat and load report
polling/                   configuration from TOSSI NMS
factory/                   configuration file and examples
metrics/                   Prometheus metrics
service/                   start-up of the server
util/                      helpers
udmtests/                  tests
docs/                      images and security policy
```

## License

Licensed under the Apache License, Version 2.0 (see [LICENSE](LICENSE)). This repository contains code from the
projects listed in References; their copyright notices are kept in the source files and in [NOTICE.txt](NOTICE.txt).

## References

| Project | Use in this repository | Licence |
|---|---|---|
| [SD-Core UDM](https://github.com/omec-project/udm) (Open Networking Foundation) | Upstream project this repository is forked from | Apache-2.0 |
| [free5GC](https://www.free5gc.org/) | Original code of SD-Core UDM | Apache-2.0 |
| [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) | OpenAPI models and clients, Milenage, NRF cache, logging | Apache-2.0 |
| TOSSI NMS | Source of the PLMN configuration | Apache-2.0 |
| [tossi-nrf](https://github.com/TOSSI-Foundation/tossi-nrf) | Registration and discovery of network functions | Apache-2.0 |
| [tossi-udr](https://github.com/TOSSI-Foundation/tossi-udr) | Storage of subscriber data | Apache-2.0 |
| [Gin](https://github.com/gin-gonic/gin) | HTTP server of the SBI | MIT |
| [golang.org/x/crypto](https://golang.org/x/crypto) | X25519 for SUCI Profile A | BSD-3-Clause |
| [google/uuid](https://github.com/google/uuid) | Identifiers | BSD-3-Clause |
| [Prometheus Go client](https://github.com/prometheus/client_golang) | Metrics | Apache-2.0 |
| [zap](https://go.uber.org/zap) | Logging | MIT |
| [urfave/cli](https://github.com/urfave/cli) | Command line | MIT |
| [go.yaml.in/yaml](https://go.yaml.in/yaml/v4) | Configuration file | Apache-2.0 |
| 3GPP TS 23.502 | Procedures for the 5G System (5GS) | Specification |
| 3GPP TS 29.503 | 5G System; Unified Data Management Services; Stage 3 | Specification |
| 3GPP TS 29.504 | 5G System; Unified Data Repository Services; Stage 3 | Specification |
| 3GPP TS 33.501 | Security architecture and procedures for 5G system | Specification |
| 3GPP TS 29.510 | 5G System; Network function repository services; Stage 3 | Specification |
