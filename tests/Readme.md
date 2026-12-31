<!--
 SPDX-License-Identifier: Apache-2.0
 SPDX-FileCopyrightText: 2026 German Federal Office for Information Security (BSI) <https://www.bsi.bund.de>
 Software-Engineering: 2026 Intevation GmbH <https://intevation.de>
-->

# Tests

The sqlite files in this folder contain different states of the application to
be able to test different scenarios.

## How to process the test cases

For each test case copy the appropriate file to the root folder of the
repository and rename it to `oqcd.sqlite`. Then follow the listed steps
and check if the experienced result is the same as the expected (interim)
result.

## General entities

All db files contain a **committee named CSAF** and the following users:

| Login    | First- and lastname | PW (without whitespace) | Admin | Role in CSAF |
| -------- | ------------------- | ----------------------- | :---: | ------------ |
| admin    |                     | tujdlX61WhpQ            |   x   |
| florence | Florence Gordon     | W8oIKyWsHk0z            |       | `chair`      |
| mason    | Mason Shaw          | 0VeMpHOOlTMc            |       |
| konrad   | Konrad Haas         | XATzUHvpCMj7            |       |
| zehra    | Zehra Can           | vG5duUgqNBht            |       |

## Test cases

### 1. Migration and initial assignment of role `chair`

Steps:

1. Copy DB file `tests/1-main-no-roles.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Run migration
5. Start backend
6. Sign in as `admin`
7. Open user settings for `florence`
8. Select role `Chair`
9. Save
10. Navigate to users and check their statuses and roles

Expected result: `Chair` is still selected.

Result: The users should have the following statuses and roles:

| Login    | Status                 | Role    |
| -------- | ---------------------- | ------- |
| florence | `Voting`               | `chair` |
| mason    | `Permanent-non-voting` |         |
| konrad   | `Non-voting`           |         |
| zehra    | `Non-voting`           |         |

### 2. Status changes

#### 2.1 Automatic calculation of status changes and transparency

Among other things this test case tests the automatic calculation of status changes made by the backend.

The DB file for this test case contains these users:

| Login    | Status                 | Role    | PW (without whitespace) |
| -------- | ---------------------- | ------- | ----------------------- |
| florence | `Voting`               | `chair` | (see above)             |
| jamie    | `Voting`               |         | WimecdEKn0Mz            |
| mason    | `Permanent-non-voting` |         | (see above)             |
| konrad   | `Non-voting`           |         | (see above)             |
| zehra    | `Non-voting`           |         | (see above)             |
| darian   | `Voting`               |         | lkGJiHSOiRAk            |
| shae     | `Non-voting`           |         | 9fFQDVNH887M            |

Steps:

1. Copy DB file `tests/2-one-meeting.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `florence`
6. Click on "chair" in the header
7. Click on "Waiting"
8. Click on "Run"
9. Select the checkbox in the rows of the users `florence`, `mason`, `zehra`, `jamie`, and `shae`
10. Click on "Mark as Attending"
11. Click on "End"

Exptected interim result: A page appears where the status "Review" is displayed. A table on this
page contains the columns "Previous Status" and "New Status". The new status should be like listed in the following table:

| Login    | New Status             | Up-/Downgrade |
| -------- | ---------------------- | ------------- |
| florence | `Voting`               | -             |
| jamie    | `Voting`               | -             |
| mason    | `Permanent-non-voting` | -             |
| konrad   | `Non-voting`           | -             |
| zehra    | `Voting`               | Upgrade       |
| darian   | `Non-Voting`           | Downgrade     |
| shae     | `Non-Voting`           | -             |

Next steps:

12. Click on "Edit" in the row with user `konrad`
13. Select the option "Voting Member" for user `konrad`
14. Click on "Apply"
15. Click on "Confirm"

Exptected interim result: The meeting overview appears. In the lower area is a section called
"Member status changes". Three entries are listed there - two that tell that the new status of `zehra` and `konrad` is "Voting Member" and one containing the status "Non-Voting Member" of
`darian`.

Next steps:

16. Click on "chair" in the header
17. Click on "Meetings overview"

Exptected interim result: A new page appears and it also contains a table in the lower area where
"Member status changes" are listed. There are entries for the two previous meetings. Below the
date of the first meeting a hint "No changes" is located and below the date of the latest meeting
the status changes are shown that were also displayed after confirming the review.

Next steps:

18. Click on "zehra" in the table at the top of this page

Exptected result: A new page appears with a "Member status history". In a table there are
two status changes. One to "Non-Voting-Member" without a value for "Changed By" (because the appropriate DB column
was added to the table in the database _after_ the migration) and one to the status "Voting
Member" which was caused by `florence`. The second entry also includes a link to the meeting
which led to the status change.

Next steps:

19. Click on "chair" in the header
20. Click on "Members overview"
21. Click on "Edit" in the row with the nickname `mason`
22. Set the status to "Non-Voting Member"
23. Click on "Apply"

Exptected interim result: The select element disappeared and the status "Non-Voting Member" is
displayed as normal text in the table row.

Next steps:

24. Click on the nickname `mason`

Expected result: A table with two entries is shown. The latest entry contains the newest status
"Non-Voting Member".

#### 2.2 Review of first meeting finished after review of second meeting

If the latest meeting was finished including the review and a previous meeting is getting reviewed after that this should have no impact on the member status of the committee members.

##### 2.2.1

Steps:

1. Copy DB file `tests/3.3-first-meeting-in-review-second-concluded.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `florence`
6. Click on "chair" in the header
7. Click on "Review" (first created meeting)
8. Click on "Confirm"
9. Click on "chair" in the header
10. Click on "Members overview"

Result: The members should have the same statuses as in the result of 2.1.

##### 2.2.2

**Currently, this test does not succeed because of the problem explained in https://github.com/csaf-auxiliary/oasis-quorum-calculator/issues/71.**

Steps:

1. Copy DB file `tests/3.3-first-meeting-in-review-second-concluded.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `florence`
6. Click on "chair" in the header
7. Click on "Review" (first created meeting)
8. Change status of `mason` to "Voting Member"
9. Click on "Confirm"
10. Click on "chair" in the header
11. Click on "Members overview"

Result: The members should have the same statuses as in the result of 2.1.

### 3. Deactivate users

Steps:

1. Copy DB file `tests/3.1-one-meeting.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `admin`
6. Click on "users" in the header
7. Select the checkbox of `mason`
8. Click on "Deactivate"

Exptected interim result: `mason` is not listed anymore.

Next steps:

9. Sign out
10. Sign in as `florence`
11. Open the first meeting (2026-09-01 06:29 UTC)

Exptected interim result: `mason` is listed in the table with the attendees.

Next steps:

12. Click on "chair" in the header
13. Click on "Create meeting"
14. Click on "Create"
15. Click on "Waiting" in the list of meetings

Expected result: `mason` is not listed as an attendee.

Next steps:

16. Sign out
17. Sign in as `admin`
18. Click on "users" in the header
19. Select the checkbox of `florence`
20. Click on "Deactivate"

Exptected interim result: `florence` is not listed anymore.

Next steps:

21. Sign out
22. Sign in as `konrad`
23. Click on the first meeting (2026-09-01 06:29 UTC)

Result: `florence` is listed in the list of attendees.

### 4. Hint about meetings in review

When there are meetings in review and a new meeting is created a message
is shown to the chairs informing about those meetings. Normal users
should not see these messages.

Steps:

1. Copy DB file `tests/5.1-one-meeting-in-review.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `mason`
6. Click on "member" in the header
7. Click on "Waiting"

Expected interim result: **No** message about the meeting in review is displayed at the top.

8. Sign out
9. Sign in as `florence`
10. Click on "chair" in the header
11. Click on "Waiting"

Expected interim result: A message at the top explains that there is one meeting
still in review. There is also a link to this meeting.

Next steps:

12. Click on "End"

Expected interim result: The message should not be visible anymore.

Next steps:

13. Click on "chair" in the header
14. Click on "Create meeting"
15. Click on "Create"
16. Click on "Waiting" in the list of meetings

Expected interim result: A message at the top explains that there are two meetings
still in review. There are also links to this meetings.

Next steps:

17. Click on "End"
18. Click on "Confirm"

Expected result: The message should not be visible.

### 5. Meetings in review from member perspective

Steps:

1. Copy DB file `tests/5.1-one-meeting-in-review.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `mason`
6. Click on "Review"

Exptected interim result: A page is open where `mason` can see that the meeting is in status "Review" but not which status changes will be made when the result is confirmed. It is not possible to change any statuses or to confirm anything.

Next steps:

7. Navigate to `/meeting_review?meeting=1&committee=1`

Exptected interim result: A page should appear which tells that the user is unauthorized.

Next steps:

8. Navigate to `/meeting_finish?meeting=1&committee=1`

Exptected interim result: A page should appear which tells that the user is unauthorized.
