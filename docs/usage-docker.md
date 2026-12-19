---
layout: page
title: Docker
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Docker

We publish a [public Docker image `moov/fincen`](https://hub.docker.com/r/moov/fincen/) from Docker Hub or use this repository.
<!--
We also have Docker images for [OpenShift](https://quay.io/repository/moov/fincen?tab=tags) published as `quay.io/moov/fincen`.
-->

Pull & start the Docker image:
```
docker pull moov/fincen:latest
docker run -p 8206:8206 -p 127.0.0.1:8207:8207 moov/fincen:latest
```

Check http server alive:
```
curl localhost:8206/ping
```
```
PONG
```

The `/validator` and `/reformat` endpoints accept `multipart/form-data` with a file field named `input`.

Validate a file on the HTTP server:
```
curl -F "input=@./data/samples/sar_batch.xml" http://localhost:8206/validator
```
```
{"status":"valid file"}
```

The same command works with the `ctr_batch.xml`, `doep_batch.xml`, `fbar_batch.xml`, and `8300_batch.xml` samples.

Reformat the file with generated attributes. Attributes are regenerated only when you send `generate_attrs=true`. You can also send `format=json` for JSON output. `/validator` accepts `disable_attrs=true` to skip attribute checks.

Send `xsd=true` to `/validator` to also validate the file against the official FinCEN batch schema for its form type. The schema files are bundled with the server, so this check does not use the network. Schema validation is off by default. It applies to XML batch files only, not to JSON files or acknowledgement files.

```
curl -F "input=@./data/samples/ctr_batch.xml" -F "xsd=true" http://localhost:8206/validator
```
```
{"status":"valid file"}
```

When the file does not pass schema validation, the response has an `xsd_errors` list:

```
{"error":"official schema validation failed: line 2: /fc2:EFilingBatchXML: required attribute PartyCount is missing","xsd_errors":[{"line":2,"path":"/fc2:EFilingBatchXML","message":"required attribute PartyCount is missing"}]}
```

A `valid file` response, with or without `xsd=true`, does not mean that FinCEN will accept the file. The BSA E-Filing System also applies business rules that this server does not check.

```
curl -F "input=@./data/samples/ctr_batch.xml" -F "generate_attrs=true" http://localhost:8206/reformat
```
```
<fc2:EFilingBatchXML TotalAmount="47000" PartyCount="6" ActivityCount="1" xsi:schemaLocation="www.fincen.gov/base https://www.fincen.gov/system/files/schema/base/EFL_CTRXBatchSchema.xsd" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:fc2="www.fincen.gov/base">
  <fc2:FormTypeCode>CTRX</fc2:FormTypeCode>
  <fc2:Activity SeqNum="1">
    ...
```

The XML output of `/reformat` does not have a `SeqNum` attribute on the root `EFilingBatchXML` element of a batch file. The official FinCEN batch schemas do not allow this attribute, so `/reformat` removes it when the input file has it. The `SeqNum` attributes on the elements in the file do not change. With `format=json`, the output keeps the root `SeqNum` value of the input file. Acknowledgement files keep the root `SeqNum` attribute.

The `/validator` and `/reformat` endpoints return these HTTP status codes:

| Status | Meaning |
|--------|---------|
| `200` | The file is valid (`/validator`), or the reformatted report is in the response body (`/reformat`). |
| `400` | The request is not `multipart/form-data`, the `input` field is missing, or the file is not an XML or JSON batch report. With `xsd=true`, the file is a JSON file or an acknowledgement file. |
| `413` | The request body is larger than the upload limit. The default limit is 32 MiB (33554432 bytes). The server does not read the remaining part of the body. See [Upload size limit](#upload-size-limit). |
| `422` | The file was read, but it does not pass validation. The `error` field shows the problem, for example `{"error":"The TotalAmount has invalid value"}`. With `xsd=true`, the `xsd_errors` field shows each schema error. |

Version v0.4.0 and earlier returned `501` for files that could not be read and for files that did not pass validation.

## Upload size limit

The `/validator` and `/reformat` endpoints do not accept a request body that is larger than 32 MiB (33554432 bytes). For a larger body, the server returns `413` with an `error` field, for example `{"error":"request body is larger than the limit of 33554432 bytes"}`. The limit applies to the full `multipart/form-data` body. This body includes the file, the other form fields, and the multipart headers.

To change the limit, set the `FINCEN_MAX_UPLOAD_BYTES` environment variable to a number of bytes:

```
docker run -p 8206:8206 -p 127.0.0.1:8207:8207 -e FINCEN_MAX_UPLOAD_BYTES=67108864 moov/fincen:latest
```

You can also set `Fincen.Uploads.MaxBytes` in the config file that `APP_CONFIG` points to. The environment variable has priority over the config file. When `Fincen.Uploads.MaxBytes` is 0, the server uses the default limit. The server does not start when `Fincen.Uploads.MaxBytes` is a negative number, or when `FINCEN_MAX_UPLOAD_BYTES` is not a positive number.

The upload size limit and `FINCEN_MAX_UPLOAD_BYTES` are not in release `v0.6.4`. They are on `master` and will be in the next release after `v0.6.4`.

## Acknowledgement files

The `/validator` and `/reformat` endpoints also accept the XML acknowledgement files that the BSA E-Filing System sends back after you submit a batch file. The `data/samples/*_acknowledgement.xml` files are examples. For an acknowledgement file, `/validator` checks the fields of the file. `/reformat` writes the acknowledgement file without the `fc2` namespace prefix, the same as FinCEN sends it.

```
curl -F "input=@./data/samples/ctr_acknowledgement.xml" http://localhost:8206/validator
```
```
{"status":"valid file"}
```

## Build the image

To build the image from this repository, run:

```
make docker
```

This command builds `moov/fincen:<version>` from `Dockerfile` and tags it as `moov/fincen:latest`. Start it with the `docker run` command above.

`make docker-openshift` builds an image from `Dockerfile.openshift` on Red Hat UBI 8 and tags it as `quay.io/moov/fincen:<version>`. This image is not published to a registry. Both images listen on the same ports and read `/configs/config.default.yml`.

The admin server on port 8207 serves the health checks and the metrics. The `docker run` command above publishes port 8207 on `127.0.0.1` only. Do not expose port 8207 to the public. In OpenShift, do not make a public route for port 8207.
