package main

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
)

func maxSampleTime(ctx context.Context, ndb newsDatabase, storyID int) (int, error) {
	var n int
	err := ndb.db.QueryRowContext(ctx, `
			select max(sampleTime) from dataset
			where id = ?
		`, storyID).Scan(&n)

	return n, errors.Wrap(err, "QueryRow count: select max(sampleTime)")
}

func rankDatapoints(ctx context.Context, ndb newsDatabase, storyID int) ([][]any, error) {
	var n int
	if err := ndb.db.QueryRowContext(ctx, "select count(*) from dataset where id = ?", storyID).Scan(&n); err != nil {
		return nil, errors.Wrap(err, "QueryRow: select count")
	}

	if n == 0 {
		return nil, ErrStoryIDNotFound
	}

	var submissionTime int64
	if err := ndb.db.QueryRowContext(ctx, "select timestamp from stories where id = ?", storyID).Scan(&submissionTime); err != nil {
		return nil, errors.Wrap(err, "QueryRow: select submissionTime")
	}

	ranks := make([][]any, 0, n)

	rows, err := ndb.db.QueryContext(ctx, "select sampleTime, rawRank, topRank, newRank, bestRank, askRank, showRank from dataset where id = ?", storyID)
	if err != nil {
		return nil, errors.Wrap(err, "Query: select ranks")
	}
	defer rows.Close()

	// rawRank, top, new, bet, ask, show
	const nRanks = 6

	for rows.Next() {
		var sampleTime int64

		var nullableRanks [nRanks]sql.NullInt32

		err = rows.Scan(&sampleTime, &nullableRanks[0], &nullableRanks[1], &nullableRanks[2], &nullableRanks[3], &nullableRanks[4], &nullableRanks[5])

		if err != nil {
			return nil, errors.Wrap(err, "rows.Scan")
		}

		row := make([]any, nRanks+1)
		row[0] = sampleTime

		for j, rank := range nullableRanks {
			if rank.Valid {
				row[j+1] = rank.Int32
			} else {
				row[j+1] = 91
			}
		}

		ranks = append(ranks, row)
	}

	err = rows.Err()

	return ranks, errors.Wrap(err, "rows.Err")
}

func upvotesDatapoints(ctx context.Context, ndb newsDatabase, storyID int, modelParams ModelParams) ([][]any, error) {
	var n int
	if err := ndb.db.QueryRowContext(ctx, "select count(*) from dataset where id = ?", storyID).Scan(&n); err != nil {
		return nil, errors.Wrap(err, "QueryRow: select count")
	}

	if n == 0 {
		return nil, ErrStoryIDNotFound
	}

	var submissionTime int64
	if err := ndb.db.QueryRowContext(ctx, "select timestamp from stories where id = ?", storyID).Scan(&submissionTime); err != nil {
		return nil, errors.Wrap(err, "QueryRow: select submissionTime")
	}

	upvotesData := make([][]any, 0, n)

	rows, err := ndb.db.QueryContext(ctx, `select sampleTime, cumulativeUpvotes, cumulativeExpectedUpvotes
 	 from dataset where id = ?`, storyID)
	if err != nil {
		return nil, errors.Wrap(err, "Query: select upvotes")
	}
	defer rows.Close()

	for rows.Next() {
		var sampleTime int64
		var upvotes int
		var expectedUpvotes float64

		err = rows.Scan(&sampleTime, &upvotes, &expectedUpvotes)

		if err != nil {
			return nil, errors.Wrap(err, "rows.Scan")
		}

		upvotesData = append(upvotesData, []any{
			sampleTime,
			int32(upvotes),
			expectedUpvotes,
			modelParams.upvoteRate(upvotes, expectedUpvotes),
		})
	}

	err = rows.Err()

	return upvotesData, errors.Wrap(err, "rows.Err")
}
