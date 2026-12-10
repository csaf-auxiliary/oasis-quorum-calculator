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

#### 2.1 Review step with status changes

Steps:

1. Copy DB file `tests/3.1-one-meeting.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `florence`
6. Navigate to `/chair` and click on "Create meeting"
7. Enter any valid value in the input `Duration`
8. Click on "Create"
9. Click on "Waiting"
10. Click on "Run"
11. Select the checkbox in the row with user `zehra`
12. Click on "Mark as Attending"
13. Click on "Conclude"

Exptected interim result: A page appears where the status "Review" is displayed. A table on this
page contains the columns "Previous Status" and "New Status". There is no difference between both
columns for any of the users. Only for user `zehra` there is a change because the previous
status is "Non-Voting Member" and the new status is "Voting-Member".

Next steps:

14. Click on "Edit" in the row with user `konrad`
15. Select the option "Voting Member" for user `konrad`
16. Click on "Apply"
17. Click on "Confirm"

Exptected interim result: The meeting overview appears. In the lower area is a section called
"Member status changes". Two entries are listed there - one for `zehra` and one for `konrad` -
which tell that these users have the new status "Voting Member".

Next steps:

18. Click on "chair" in the header
19. Click on "Meetings overview"

Exptected interim result: A new page appears and it also contains a table in the lower area where
"Member status changes" are listed. There are entries for the two previous meetings. Below the
date of the first meeting a hint "No changes" is located and below the date of the latest meeting
the status changes of `zehra` and `konrad` are shown.

Next steps:

20. Click on "zehra" in the table at the top of this page

Exptected result: A new page appears with a "Member status history". In a table there are
two status changes. One from "Non-Voting-Member" without a value for Login (because this field
was added to the table in the database _after_ the migration) and one to the status "Voting
Member" which was caused by `florence`. The second entry also includes a link to the meeting
which led to the status change.

#### 2.2 Status change in the members overview of the committee

Steps:

1. Copy DB file `tests/3.2-two-meetings.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `florence`
6. Click on "chair" in the header
7. Click on "Members overview"
8. Click on "Edit" in the row with the nickname `mason`
9. Set the status to "Non-Voting Member"
10. Click on "Apply"

Exptected interim result: The select element disappeared and the status "Non-Voting Member" is
displayed as normal text in the table row.

Steps:

11. Click on the nickname `mason`

Expected result: A table with two entries is shown. The latest entry contains the newest status
"Non-Voting Member".

#### 2.3 Review of first meeting finished after review of second meeting

If the latest meeting was finished including the review and a previous meeting is getting reviewed after that this should have no impact on the member status of the committee members.

##### 2.3.1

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

##### 2.3.2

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

### 3. Deactivate user

#### 3.1 Deactivate a normal user

Steps:

1. Copy DB file `tests/3.2-two-meetings.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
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

#### 3.2 Deactivate chair

Steps:

1. Copy DB file `tests/3.2-two-meetings.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `admin`
6. Click on "users" in the header
7. Select the checkbox of `florence`
8. Click on "Deactivate"

Exptected interim result: `florence` is not listed anymore.

Next steps:

9. Sign out
10. Sign in as `mason`
11. Click on the first meeting

Result: `florence` is listed in the list of attendees.

### 4. Hint about meetings in review

#### 4.1 Hint about single meeting in review

Steps:

1. Copy DB file `tests/5.1-one-meeting-in-review.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `florence`
6. Click on "chair" in the header
7. Click on "Waiting"

Expected interim result: A message at the top explains that there is one meeting
still in review. There is also a link to this meeting.

Next steps:

8. Click on "Conclude"

Expected interim result: The message should not be visible anymore.

9. Click on "Confirm"

Expected result: The message should still not be visible.

#### 4.2 Hint about two meetings in review

Steps:

1. Copy DB file `tests/5.2-two-meetings-in-review.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `florence`
6. Click on "chair" in the header
7. Click on "Waiting"

Expected result: A message at the top explains that there are two meetings
still in review. There are also links to this meetings.

#### 4.3 No hint about meetings in review for normal users

Steps:

1. Copy DB file `tests/5.2-two-meetings-in-review.sqlite` to the root directory of this repository and rename it to `oqcd.sqlite`
2. Checkout branch `add-review-step`
3. Run `make`
4. Start backend
5. Sign in as `mason`
6. Click on "chair" in the header
7. Click on "Waiting"

Expected result: **No** message about meeting in review is displayed at the top.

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
