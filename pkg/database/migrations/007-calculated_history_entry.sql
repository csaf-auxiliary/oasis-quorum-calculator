-- SPDX-License-Identifier: Apache-2.0
-- SPDX-FileCopyrightText: 2026 German Federal Office for Information Security (BSI) <https://www.bsi.bund.de>
-- Software-Engineering: 2026 Intevation GmbH <https://intevation.de>

ALTER TABLE member_history RENAME COLUMN
    pending TO auto_calculated;
