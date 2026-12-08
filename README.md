<!--
 SPDX-License-Identifier: Apache-2.0
 SPDX-FileCopyrightText: 2025 German Federal Office for Information Security (BSI) <https://www.bsi.bund.de>
 Software-Engineering: 2025 Intevation GmbH <https://intevation.de>
-->

# oasis-quorum-calculator

:warning: **This is work in progress!**

A simple tool to calculate the quorum for OASIS TCs (definitely JavaScript-free)


See [how to build](./docs/build.md).

### initial setup

Create an initial config file and notices file:
```shell
cp docs/example-oqcd.toml oqcd.toml
cp docs/example-notices.tmpl web/templates/notices.tmpl
```

Do the initial database migration.
```shell
OQC_DB_MIGRATE=true ./bin/oqcd
```

Extract the password of `admin`. Use it to log in.
```shell
grep -oP 'user=admin.+password=\K[0-9a-zA-Z]+' oqcd.log
```

The sessions are signed with a key.
To have sessions that survive restaring oqcd
you need to store the signing secret into the config file.
```shell
sed -i -e "s|^#secret =.*|secret = \"$(grep -oP 'session key.+secret=\K[0-9a-f]+' oqcd.log)\"|" \
       -e 's|^#\[sessions\]|[sessions]|' oqcd.toml
```

### Start
```shell
./bin/oqcd
```

or see the [install hints](./docs/installation.md).

### License
Oasis-Quorum-Calculator (OQC) is Free Software.

Source code written for OQC is placed under the
[Apache License, Version 2.0](LICENSES/Apache-2.0.txt).

```
 SPDX-License-Identifier: Apache-2.0
 SPDX-FileCopyrightText: 2025 German Federal Office for Information Security (BSI) <https://www.bsi.bund.de>
 Software-Engineering: 2025 Intevation GmbH <https://intevation.de>
```

OQC depends on third party Free Software components
which have their own right holders and licenses.
To our best knowledge (at the time when they were added)
the dependencies are upwards compatible.

The top level dependencies can be seen from [go.mod](./go.mod).

#### OpenMoji

OQC uses OpenMoji emojis as icons: https://github.com/hfg-gmuend/openmoji#license. The following files
stem from the artifact `openmoji-font.zip` of an OpenMoji-Release:

- `web/static/fonts/OpenMoji-black-glyf.woff2`
- `web/static/styles/openmoji.css`
