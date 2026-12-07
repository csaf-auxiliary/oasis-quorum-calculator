<!--
 SPDX-License-Identifier: Apache-2.0
 SPDX-FileCopyrightText: 2025 German Federal Office for Information Security (BSI) <https://www.bsi.bund.de>
 Software-Engineering: 2025 Intevation GmbH <https://intevation.de>
-->

# Build

To build OQC you need a
[Go compiler](https://go.dev/dl/) at least of version 1.26.11.

OQC uses [SQLite 3](https://www.sqlite.org) which is written in C
as its database backend. So you need a working `gcc` compiler.
SQLite will be directly compiled into the program.

On a GNU/Linux system say:

```shell
make
```

The compiled binary can be found under `bin/oqcd`.
