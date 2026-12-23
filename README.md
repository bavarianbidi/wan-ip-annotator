# wan-ip-annotator

Synchronize a FritzBox's external IPv4 address to matching Kubernetes Gateway
resources for use by ExternalDNS.

## Description

```text
+---------------------------+
| FritzBox router           |
+-------------+-------------+
              | external IPv4
              v
+---------------------------+
| FritzBox controller       |
| (FritzBox reconciliation) |
+-------------+-------------+
              | writes status
              v
+---------------------------+
| FritzBox resource         |
| status: external IPv4     |
+-------------+-------------+
              | reads IP
              v
+---------------------------+       +-------------------+
| Gateway controller        | <---- | Gateway resources |
| (Gateway reconciliation) |        | with router labels|
+-------------+-------------+       +-------------------+
              | sets ExternalDNS target on matching Gateways
              |
              +-------------------+-------------------+
              v                   v                   v
       +-------------+     +-------------+     +-------------+
       | Gateway 1   |     | Gateway 2   |     | Gateway ... |
       | target: IP  |     | target: IP  |     | target: IP  |
       +-------------+     +-------------+     +-------------+
```

Gateways reference the FritzBox using the `router.wan-ip-annotator.io/type`,
`router.wan-ip-annotator.io/name`, and `router.wan-ip-annotator.io/namespace`
labels. The controller sets `external-dns.kubernetes.io/target` to the external
IPv4 address on matching Gateways.

## License

Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
