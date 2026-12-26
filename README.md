# wan-ip-annotator

Synchronize a FritzBox's external IPv4 address to matching Kubernetes Gateway
resources for use by ExternalDNS.

## Description

```text
+---------------------------+ 
| FritzBox controller       |                     +---------------------------+
| (FritzBox reconciliation) | --- reads --------> | FritzBox router           |
+-------------+-------------+     external IPv4   +---------------------------+ 
              |
              | writes status
              v
+---------------------------+                     +---------------------------+
| FritzBox CR               | <--- reads -------- | Gateway controller        | 
| status: external IPv4     |      IP from status | (Gateway reconciliation)  |
+---------------------------+                     +---------------------------+
                                                          |
                                                      sets ExternalDNS target 
                                                      on matching Gateways
                             +-------------------+        |
                             | Gateway resources | <------+
                             | with router labels|
                             +--------+----------+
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
