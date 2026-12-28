//
// FilePath    : go-utils\redis\stream\consumer\factory_test.go
// Author      : jiaopengzi
// Blog        : https://jiaopengzi.com
// Copyright   : Copyright (c) 2026 by jiaopengzi, All Rights Reserved.
// Description : 并发消费者退出竞态回归。
//

package consumer

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/redis/go-redis/v9"
)

type groupStub struct{ redis.UniversalClient }

func (groupStub) XPending(context.Context, string, string) *redis.XPendingCmd {
	return redis.NewXPendingResult(&redis.XPending{}, nil)
}

func (groupStub) XInfoConsumers(ctx context.Context, stream, group string) *redis.XInfoConsumersCmd {
	cmd := redis.NewXInfoConsumersCmd(ctx, stream, group)
	cmd.SetVal([]redis.XInfoConsumer{{Name: "one"}, {Name: "two"}})
	return cmd
}

func TestManageConsumersCancelTogether(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := ManageConsumers(&ConsumerConfig[string]{Ctx: ctx, StreamName: "jobs", GroupName: "workers", ConfigCount: 2, Rdb: groupStub{}}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
	})
}
