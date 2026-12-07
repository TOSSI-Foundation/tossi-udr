<!-- SPDX-FileCopyrightText: 2026 TOSSI Foundation -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

<p align="center">
  <img src="docs/images/tossi_logo.webp" width="96" alt="TOSSI logo">
</p>

<h1 align="center">TOSSI Core UDR</h1>

<p align="center">
  The Unified Data Repository of TOSSI Core: it stores subscription, policy and application data for the other network functions.
</p>

<p align="center">
  <a href="https://github.com/TOSSI-Foundation/TOSSI-CORE"><b>TOSSI Core</b></a>
  &nbsp;·&nbsp;
  <a href="https://tossi.org/docs/">Documentation</a>
  &nbsp;·&nbsp;
  <a href="#build-from-source">Build from source</a>
</p>

## Overview

The UDR serves the Nudr_DataRepository service (TS 29.504). The UDM, PCF and NEF read and write subscriber data,
policy data and application data through it. The data is kept in MongoDB. The UDR registers with the NRF and gets
its PLMN configuration from the NMS.

TOSSI Core UDR is based on the SD-Core UDR (Open Networking Foundation), which is derived from free5GC.

| Item | Value |
|---|---|
| Version | 3.1.2 (file `VERSION`) |
| Go module | `github.com/TOSSI-Foundation/tossi-udr` |
| Shared libraries | tossi-libs (OpenAPI models, HTTP and MongoDB helpers, logger) |
| Licence | Apache-2.0 |

## What TOSSI adds

These changes are TOSSI work on top of the upstream UDR. The full record is in the git history.

| Change | Description |
|---|---|
| Application data routes | The `influenceData` and `pfds` routes answered 501 although the producer logic existed. They now call the producers, so the NEF can store Traffic Influence and PFD data and the SMF can read PFDs. |
| BDT data routes | GET, PUT and DELETE on `policy-data/bdt-data` now call their producers, so the PCF can answer background data transfer requests (TS 29.554). PATCH still answers 501. |
| Query parameters | Application data queries accept the 3GPP parameter name and the spellings that existing free5GC and SD-Core clients send. |
| NF load in the NRF heart-beat | With `enableNfLoadReport`, each heart-beat carries the UDR's CPU load (TS 29.510). |
| TOSSI Core logging | Structured log lines in the TOSSI Core format, using tossi-libs. |
| Rebranding | Module path and database names changed to TOSSI names. |

## Interfaces

| Interface | Peer | Protocol and specification |
|---|---|---|
| N35, N36 and NEF access | UDM, PCF, NEF | Nudr_DataRepository (TS 29.504) |
| NRF | NRF | Nnrf_NFManagement (TS 29.510) |
| Database | MongoDB | MongoDB wire protocol |

Prometheus metrics are served on port 8080.

## Configuration

The UDR is started with one configuration file:

```sh
udr -cfg factory/udr_config.yaml
```

Sample files are in [`factory/`](factory). Main settings of the `configuration` section:

| Key | Use |
|---|---|
| `sbi` | Scheme, register and binding address, port and TLS files of the SBI |
| `mongodb` | Database name and URL, and the database for authentication keys |
| `nrfUri` | Address of the NRF |
| `webuiUri` | Address of the NMS the UDR polls every 5 seconds for PLMN configuration (`/nfconfig/plmn`). Default `http://webui:5001`. |
| `enableNfLoadReport`, `nfLoadCpus` | NF load in the NRF heart-beat |

In TOSSI Core, the UDR is configured and started by the deployment, and the PLMN settings come from TOSSI NMS.

## Build from source

The module uses tossi-libs from a sibling folder (`replace ... => ../tossi-libs` in `go.mod`), so check out both
repositories side by side:

```sh
git clone https://github.com/TOSSI-Foundation/tossi-libs
git clone https://github.com/TOSSI-Foundation/tossi-udr
cd tossi-udr

make build          # binary in bin/udr
make test-local     # unit tests
```

Container image (tossi-libs is a second build context):

```sh
docker build --build-context tossilibs=../tossi-libs -t tossi/udr:dev .
```

`make help` lists the other targets.

## Project layout

```text
consumer/        NRF client
context/         UDR context
datarepository/  Nudr_DataRepository routes and handlers
factory/         configuration loading and sample files
metrics/         Prometheus metrics
nfregistration/  NRF registration, heart-beat and load report
polling/         configuration polling from the NMS
producer/        data repository procedures and database access
service/         start-up
docs/            images and security notes
```

## License

Licensed under the Apache License, Version 2.0 (see [LICENSE](LICENSE)). This repository contains code from the
projects listed in References; their copyright notices are kept in the source files and in [NOTICE.txt](NOTICE.txt).

## References

| Project | Use in this repository | Licence |
|---|---|---|
| [SD-Core UDR](https://github.com/omec-project/udr) (Open Networking Foundation) | Upstream project this UDR is forked from | Apache-2.0 |
| [free5GC](https://www.free5gc.org/) | Origin of the SD-Core UDR | Apache-2.0 |
| [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) | OpenAPI models, HTTP and MongoDB helpers, logger | Apache-2.0 |
| TOSSI NMS | PLMN configuration (polled over HTTP) | |
| [MongoDB Go Driver](https://go.mongodb.org/mongo-driver) | Data storage | Apache-2.0 |
| [Gin](https://github.com/gin-gonic/gin) | HTTP server for the SBI | MIT |
| [json-patch](https://github.com/evanphx/json-patch) | JSON Patch on stored documents | BSD-3-Clause |
| [mapstructure](https://github.com/go-viper/mapstructure) | Decoding of stored documents | MIT |
| [Prometheus Go client](https://github.com/prometheus/client_golang) | Metrics | Apache-2.0 |
| [zap](https://go.uber.org/zap) | Logging | MIT |
| [urfave/cli](https://github.com/urfave/cli) | Command line | MIT |
| 3GPP TS 29.504 | Unified Data Repository Services | Specification |
| 3GPP TS 29.510 | Network Function Repository Services | Specification |
| 3GPP TS 29.554 | Background Data Transfer Policy Control Service | Specification |
