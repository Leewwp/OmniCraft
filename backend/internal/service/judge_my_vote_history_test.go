package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"omnicraft/backend/config"
	"omnicraft/backend/internal/model"
	"omnicraft/backend/internal/repository"
	"omnicraft/backend/internal/testutil"
)

// #1022：GetMyVoteHistory —— 仅本人投票、created_at 倒序、分页边界与
// 理由赞/踩聚合（LEFT JOIN judge_reason_votes）。

func setupMyVoteHistoryStack(t *testing.T) (*JudgeService, *gorm.DB) {
	t.Helper()
	db := testutil.OpenEphemeralPostgres(t)
	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, db.AutoMigrate(
		&model.User{}, &model.ContentItem{}, &model.JudgeCase{}, &model.JudgeVote{},
		&model.JudgeReasonVote{}, &model.JudgeQualification{},
	))
	cfg := &config.Config{Judge: config.JudgeConfig{MinVotesRequired: 5, PassThreshold: 0.6}}
	return NewJudgeService(repository.NewJudgeRepository(db), NewReputationService(db), cfg), db
}

func seedMyVoteHistoryCase(t *testing.T, db *gorm.DB, status string, age time.Duration) *model.JudgeCase {
	t.Helper()
	author := seedReviewUser(t, db)
	content := model.ContentItem{
		Title: "history case content", AuthorID: author, Zone: "original",
		Category: "game", ContentType: "article", Status: "under_review", IsPublic: true,
	}
	require.NoError(t, db.Create(&content).Error)
	judgeCase := model.JudgeCase{
		TargetType: "article", TargetID: content.ID, Status: status, MinVotes: 5,
	}
	require.NoError(t, db.Create(&judgeCase).Error)
	if status != "open" {
		closedAt := time.Now().Add(-age)
		require.NoError(t, db.Model(&model.JudgeCase{}).Where("id = ?", judgeCase.ID).
			Updates(map[string]interface{}{"closed_at": closedAt}).Error)
	}
	return &judgeCase
}

func TestGetMyVoteHistoryOrdersByCreatedAtDescAndPaginates(t *testing.T) {
	judgeSvc, db := setupMyVoteHistoryStack(t)
	judgeID := seedReviewUser(t, db)
	otherID := seedReviewUser(t, db)

	oldCase := seedMyVoteHistoryCase(t, db, "open", 2*time.Hour)
	newCase := seedMyVoteHistoryCase(t, db, "closed_reject", time.Hour)

	voteOld := model.JudgeVote{
		CaseID: oldCase.ID, JudgeID: judgeID, Vote: "reject",
		Reason: "old vote reason", CreatedAt: time.Now().Add(-2 * time.Hour),
	}
	require.NoError(t, db.Create(&voteOld).Error)
	voteNew := model.JudgeVote{
		CaseID: newCase.ID, JudgeID: judgeID, Vote: "approve",
		Reason: "new vote reason", CreatedAt: time.Now().Add(-1 * time.Hour),
	}
	require.NoError(t, db.Create(&voteNew).Error)
	// 他人投票不得混入本人历史。
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: newCase.ID, JudgeID: otherID, Vote: "reject",
		CreatedAt: time.Now(),
	}).Error)
	// 他人对进行中案件的投票——open 案件计数应实时聚合全部判官投票。
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: oldCase.ID, JudgeID: otherID, Vote: "approve",
		CreatedAt: time.Now().Add(-90 * time.Minute),
	}).Error)
	// 结案案件以 CloseCase 回填的终态计数列为准。
	require.NoError(t, db.Model(&model.JudgeCase{}).Where("id = ?", newCase.ID).
		Updates(map[string]interface{}{"vote_approve": 1, "vote_reject": 1}).Error)
	// 本人新投票上的理由赞/踩各一票。
	require.NoError(t, db.Create(&model.JudgeReasonVote{
		ReasonOwnerVoteID: voteNew.ID, VoterID: otherID, VoteType: "up",
	}).Error)
	require.NoError(t, db.Create(&model.JudgeReasonVote{
		ReasonOwnerVoteID: voteNew.ID, VoterID: seedReviewUser(t, db), VoteType: "down",
	}).Error)

	rows, total, err := judgeSvc.GetMyVoteHistory(judgeID, 1, 20)
	require.NoError(t, err)
	require.Equal(t, int64(2), total, "total 只计本人投票")
	require.Len(t, rows, 2)
	require.Equal(t, newCase.ID, rows[0].CaseID, "created_at 倒序：新投票在前")
	require.Equal(t, "approve", rows[0].MyVote)
	require.Equal(t, "closed_reject", rows[0].CaseStatus)
	require.NotNil(t, rows[0].ClosedAt)
	require.Equal(t, int64(1), rows[0].Upvotes, "理由赞数应聚合 reason votes")
	require.Equal(t, int64(1), rows[0].Downvotes, "理由踩数应聚合 reason votes")
	require.Equal(t, int64(1), rows[0].VoteApprove, "closed 案件读终态计数列")
	require.Equal(t, int64(1), rows[0].VoteReject, "closed 案件读终态计数列")
	require.Equal(t, oldCase.ID, rows[1].CaseID)
	require.Equal(t, "open", rows[1].CaseStatus)
	require.Nil(t, rows[1].ClosedAt)
	require.Equal(t, int64(0), rows[1].Upvotes)
	require.Equal(t, int64(1), rows[1].VoteApprove, "open 案件按 judge_votes 实时聚合 approve")
	require.Equal(t, int64(1), rows[1].VoteReject, "open 案件按 judge_votes 实时聚合 reject")
	require.Equal(t, 5, rows[1].MinVotes)

	// 分页：page_size=1 → 每页一行，第二页是旧投票。
	page1, total, err := judgeSvc.GetMyVoteHistory(judgeID, 1, 1)
	require.NoError(t, err)
	require.Equal(t, int64(2), total)
	require.Len(t, page1, 1)
	require.Equal(t, newCase.ID, page1[0].CaseID)
	page2, _, err := judgeSvc.GetMyVoteHistory(judgeID, 2, 1)
	require.NoError(t, err)
	require.Len(t, page2, 1)
	require.Equal(t, oldCase.ID, page2[0].CaseID)
}

// #1038：open 案件计数列在 CloseCase 前恒为 0，历史行必须实时聚合
// judge_votes；closed_* 行保持读终态计数列不变。
func TestGetMyVoteHistoryOpenCaseUsesLiveVoteCounts(t *testing.T) {
	judgeSvc, db := setupMyVoteHistoryStack(t)
	judgeID := seedReviewUser(t, db)
	otherID := seedReviewUser(t, db)
	thirdID := seedReviewUser(t, db)

	openCase := seedMyVoteHistoryCase(t, db, "open", 0)
	// 伪造/陈旧的存储计数：open 行不应采用。
	require.NoError(t, db.Model(&model.JudgeCase{}).Where("id = ?", openCase.ID).
		Updates(map[string]interface{}{"vote_approve": 9, "vote_reject": 9}).Error)
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: openCase.ID, JudgeID: judgeID, Vote: "reject",
		CreatedAt: time.Now().Add(-2 * time.Hour),
	}).Error)
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: openCase.ID, JudgeID: otherID, Vote: "approve",
		CreatedAt: time.Now().Add(-1 * time.Hour),
	}).Error)
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: openCase.ID, JudgeID: thirdID, Vote: "approve",
		CreatedAt: time.Now(),
	}).Error)

	closedCase := seedMyVoteHistoryCase(t, db, "closed_reject", time.Hour)
	// 终态计数列：故意与 judge_votes 行数不同，验证 closed 行读计数列。
	require.NoError(t, db.Model(&model.JudgeCase{}).Where("id = ?", closedCase.ID).
		Updates(map[string]interface{}{"vote_approve": 7, "vote_reject": 3}).Error)
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: closedCase.ID, JudgeID: judgeID, Vote: "approve",
		CreatedAt: time.Now().Add(-30 * time.Minute),
	}).Error)

	rows, total, err := judgeSvc.GetMyVoteHistory(judgeID, 1, 20)
	require.NoError(t, err)
	require.Equal(t, int64(2), total)
	require.Len(t, rows, 2)

	require.Equal(t, closedCase.ID, rows[0].CaseID)
	require.Equal(t, "closed_reject", rows[0].CaseStatus)
	require.Equal(t, int64(7), rows[0].VoteApprove, "closed 行保留终态计数列")
	require.Equal(t, int64(3), rows[0].VoteReject, "closed 行保留终态计数列")

	require.Equal(t, openCase.ID, rows[1].CaseID)
	require.Equal(t, "open", rows[1].CaseStatus)
	require.Equal(t, int64(2), rows[1].VoteApprove, "open 行实时聚合全部 approve 票")
	require.Equal(t, int64(1), rows[1].VoteReject, "open 行实时聚合全部 reject 票")
}

// #1038：判官队列返回的 open 案件计数同样须实时聚合 judge_votes，
// 否则 ReviewCard 的投票进度恒显示 0/min_votes。
func TestGetJudgeQueueOpenCasesUseLiveVoteCounts(t *testing.T) {
	judgeSvc, db := setupMyVoteHistoryStack(t)
	judgeID := seedReviewUser(t, db)
	otherID := seedReviewUser(t, db)
	thirdID := seedReviewUser(t, db)
	require.NoError(t, db.Create(&model.JudgeQualification{
		UserID: judgeID, ContentType: "article", IsActive: true,
	}).Error)

	openCase := seedMyVoteHistoryCase(t, db, "open", 0)
	// 存储计数陈旧：队列行不应采用。
	require.NoError(t, db.Model(&model.JudgeCase{}).Where("id = ?", openCase.ID).
		Updates(map[string]interface{}{"vote_approve": 4, "vote_reject": 4}).Error)
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: openCase.ID, JudgeID: otherID, Vote: "approve",
		CreatedAt: time.Now().Add(-2 * time.Hour),
	}).Error)
	require.NoError(t, db.Create(&model.JudgeVote{
		CaseID: openCase.ID, JudgeID: thirdID, Vote: "reject",
		CreatedAt: time.Now().Add(-1 * time.Hour),
	}).Error)

	cases, total, err := judgeSvc.GetJudgeQueue(judgeID, 1, 20)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, cases, 1)
	require.Equal(t, openCase.ID, cases[0].ID)
	require.Equal(t, 1, cases[0].VoteApprove, "队列 open 案件实时聚合 approve")
	require.Equal(t, 1, cases[0].VoteReject, "队列 open 案件实时聚合 reject")
	require.Equal(t, 5, cases[0].MinVotes)
}
