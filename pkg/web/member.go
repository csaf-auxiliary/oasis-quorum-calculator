// This file is Free Software under the Apache-2.0 License
// without warranty, see README.md and LICENSE for details.
//
// SPDX-License-Identifier: Apache-2.0
//
// SPDX-FileCopyrightText: 2025 German Federal Office for Information Security (BSI) <https://www.bsi.bund.de>
// Software-Engineering: 2025 Intevation GmbH <https://intevation.de>

package web

import (
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/csaf-auxiliary/oasis-quorum-calculator/pkg/auth"
	"github.com/csaf-auxiliary/oasis-quorum-calculator/pkg/misc"
	"github.com/csaf-auxiliary/oasis-quorum-calculator/pkg/models"
)

func (c *Controller) member(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user := auth.UserFromContext(ctx)
	meetings, err := models.LoadMeetings(
		ctx, c.db,
		misc.Map(user.Committees(), (*models.Committee).GetID))
	if !check(w, r, err) {
		return
	}
	attended, err := models.AttendedMeetings(ctx, c.db, user.Nickname)
	if !check(w, r, err) {
		return
	}
	committees, err := models.LoadCommittees(ctx, c.db)
	if !check(w, r, err) {
		return
	}
	var otherCommittees []models.Committee
	for _, committee := range committees {
		found := false
		for userCommittee := range user.Committees() {
			if userCommittee.ID == committee.ID {
				found = true
				continue
			}
		}
		if found == false {
			otherCommittees = append(otherCommittees, *committee)
		}
	}
	data := templateData{
		"Session":         auth.SessionFromContext(ctx),
		"User":            user,
		"Meetings":        meetings,
		"Attended":        attended,
		"OtherCommittees": otherCommittees,
	}
	check(w, r, c.tmpls.ExecuteTemplate(w, "member.tmpl", data))
}

func (c *Controller) memberAttend(w http.ResponseWriter, r *http.Request) {
	var (
		meetingID, err1   = misc.Atoi64(r.FormValue("meeting"))
		committeeID, err2 = misc.Atoi64(r.FormValue("committee"))
		attend, err3      = strconv.ParseBool(r.FormValue("attend"))
		ctx               = r.Context()
	)
	if !checkParam(w, err1, err2, err3) {
		return
	}
	meeting, err := models.LoadMeeting(ctx, c.db, meetingID, committeeID)
	if !check(w, r, err) {
		return
	}
	if meeting == nil || meeting.Status != models.MeetingRunning {
		c.member(w, r)
		return
	}
	user := auth.UserFromContext(ctx)
	ms := user.FindMembershipCriterion(models.MembershipByID(committeeID))
	voting := ms.Status == models.Voting
	if !check(w, r, models.UpdateAttendee(ctx, c.db, meetingID, user.Nickname, attend, voting)) {
		return
	}
	// new parameter where to redirect
	redirect := r.FormValue("redirect")

	switch redirect {
	case "meeting_status":
		sessionID := r.FormValue("SESSIONID")
		target := fmt.Sprintf("/meeting_status?SESSIONID=%s&meeting=%d&committee=%d", sessionID, meetingID, committeeID)
		http.Redirect(w, r, target, http.StatusSeeOther)
	default:
		c.member(w, r)
	}
}

func (c *Controller) memberStatusEdit(w http.ResponseWriter, r *http.Request) {
	var (
		committeeID, err1 = misc.Atoi64(r.FormValue("committee"))
		formMeetingID     = r.FormValue("meeting")
		nickname          = r.FormValue("nickname")
		status            = r.FormValue("status")
	)
	if !checkParam(w, err1) {
		return
	}
	if nickname == "" {
		return
	}
	if status == "" {
		return
	}
	var meetingID int64 = -1
	if formMeetingID != "" {
		meetingID, err1 = misc.Atoi64(formMeetingID)
		if !checkParam(w, err1) {
			return
		}
	}
	data := templateData{
		"CommitteeID": committeeID,
		"MeetingID":   meetingID,
		"Nickname":    nickname,
		"Status":      status,
	}
	check(w, r, c.htmxTmpls.ExecuteTemplate(w, "member_status_edit.tmpl", data))
}

func (c *Controller) memberStatusStore(w http.ResponseWriter, r *http.Request) {
	var (
		committeeID, err1 = misc.Atoi64(r.FormValue("committee"))
		formMeetingID     = r.FormValue("meeting")
		nickname          = r.FormValue("nickname")
		status            = r.FormValue("status")
		ctx               = r.Context()
	)
	committee, err := models.LoadCommittee(ctx, c.db, committeeID)
	if !check(w, r, err) {
		return
	}
	user := auth.UserFromContext(ctx)
	if !checkParam(w, err1) {
		return
	}
	if nickname == "" || status == "" {
		return
	}

	membershipStatus, err := models.ParseMemberStatus(status)
	if err != nil {
		return
	}
	db := c.db
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	var meetingID int64 = -1
	autoCalculated := false
	defer tx.Rollback()
	// If formMeetingID is not empty the change happens as part of a meeting. If not the status
	// is updated from somewhere else e.g. the member overview.
	if formMeetingID != "" {
		meetingID, err = misc.Atoi64(formMeetingID)
		if !checkParam(w, err) {
			return
		}

		userHistory, err := models.LoadUserHistoryForMeetingTx(ctx, tx, nickname, meetingID)
		if !check(w, r, err) {
			return
		}
		length := len(userHistory)
		target := &models.UserHistoryEntry{DecisionReason: &meetingID, AutoCalculated: false}
		idx, found := slices.BinarySearchFunc(userHistory, target, func(a, b *models.UserHistoryEntry) int {
			if result := a.Since.Compare(b.Since); result != 0 {
				return result
			}
			if a.AutoCalculated == b.AutoCalculated {
				return 0
			}
			// does not matter if 1 or -1
			return -1
		})
		if length > 0 && found {
			manuallyCreatedEntry := userHistory[idx]
			since := manuallyCreatedEntry.Since
			autoCalculated = true
			err = models.UpdateUserHistoryEntryTx(ctx, tx, membershipStatus, nickname, since, autoCalculated)
		} else {
			err = models.AddUserHistoryEntryTx(
				ctx,
				tx,
				committeeID,
				membershipStatus,
				time.Now(),
				nickname,
				autoCalculated,
				&meetingID,
				user.Nickname,
			)
		}
	} else {
		err = models.UpdateUserCommitteeStatusTx(
			ctx,
			tx,
			misc.Pair(nickname, membershipStatus),
			committeeID,
			time.Now(),
			autoCalculated,
			nil,
			&user.Nickname,
		)
	}
	if !check(w, r, err) {
		log.Printf("updating membership status failed: %v", err.Error())
		return
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("updating temporary member status failed: %v", err)
	}

	data := templateData{
		"Committee":      committee,
		"MeetingID":      meetingID,
		"Nickname":       nickname,
		"Status":         membershipStatus,
		"AutoCalculated": autoCalculated,
		"User":           user,
	}
	check(w, r, c.htmxTmpls.ExecuteTemplate(w, "member_status_display.tmpl", data))
}

func (c *Controller) absentOverview(w http.ResponseWriter, r *http.Request) {
	var (
		committeeID, err = misc.Atoi64(r.FormValue("committee"))
		ctx              = r.Context()
	)
	if !checkParam(w, err) {
		return
	}
	user := auth.UserFromContext(ctx)
	memberAbsent, err := models.LoadAbsent(ctx, c.db, committeeID)
	if !check(w, r, err) {
		return
	}
	committee, err := models.LoadCommittee(ctx, c.db, committeeID)
	if !check(w, r, err) {
		return
	}
	if !user.IsMember(committee.Name) {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}
	members, err := models.LoadCommitteeUsers(ctx, c.db, committeeID, nil)
	if !check(w, r, err) {
		return
	}

	data := templateData{
		"Session":      auth.SessionFromContext(ctx),
		"User":         user,
		"Committee":    committee,
		"Members":      members,
		"MemberAbsent": memberAbsent,
	}
	check(w, r, c.tmpls.ExecuteTemplate(w, "absent_overview.tmpl", data))
}
