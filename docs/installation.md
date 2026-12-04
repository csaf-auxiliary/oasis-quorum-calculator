<!--
 This file is Free Software under the Apache-2.0 License
 without warranty, see README.md and LICENSES/Apache-2.0.txt for details.

 SPDX-License-Identifier: Apache-2.0

 SPDX-FileCopyrightText: 2025 German Federal Office for Information Security (BSI) <https://www.bsi.bund.de>
 Software-Engineering: 2025 Intevation GmbH <https://intevation.de>
-->

# Hints for installing oqc

A few recommendations how to run oqc 
(writen for Debian GNU/Linux 12 Bookworm).
(**may not be fully tested**)

* Use a new user `adduser oqc`
* create directory like /opt/oqc`
* use caddy for `reverse_proxy unix//run/oqc/oqc_8083.sock`


(after initialisation of the database)

## Install to directory

* `bin/oqcd`
* `oqcd.sqlite`
* `oqcd.toml`
* `web/` <- this has the templates

## example system.service
To autostart it, use systemd with the user,
e.g. `/etc/systemd/system/oqc.service`:

```
[Unit]
Description=OQCd
After=network.target

[Service]
Type=idle
User=oqc
Group=oqc
RuntimeDirectory=oqc
WorkingDirectory=/opt/oqc
ExecStart=/opt/oqc/bin/oqcd -c /opt/oqc/oqcd.toml

[Install]
WantedBy=multi-user.target
```

(both caddy (by root) and oqc (by the user)
need to be enabled and started with systemctl)
