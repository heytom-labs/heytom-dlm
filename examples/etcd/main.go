package main

import (
	"context"
	"fmt"
	"log"
	"time"

	dlm "github.com/heytom-labs/heytom-dlm"
	"github.com/heytom-labs/heytom-dlm/etcd"
	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	// 创建etcd客户端
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("Failed to create etcd client: %v", err)
	}
	defer client.Close()

	// 创建etcd分布式锁
	var locker dlm.DistributedLocker = etcd.NewEtcdLocker(client)

	ctx := context.Background()
	key := "/locks/my-resource"

	// 获取锁
	token, err := locker.Lock(ctx, key, 10*time.Second, 5*time.Second)
	if err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}
	fmt.Printf("Lock acquired with token: %s\n", token)

	// 执行业务逻辑
	fmt.Println("Doing some work...")
	time.Sleep(2 * time.Second)

	// 刷新锁
	if err := locker.Refresh(ctx, key, token, 10*time.Second); err != nil {
		log.Printf("Failed to refresh lock: %v", err)
	} else {
		fmt.Println("Lock refreshed")
	}

	// 检查锁状态
	locked, err := locker.IsLocked(ctx, key)
	if err != nil {
		log.Printf("Failed to check lock: %v", err)
	} else {
		fmt.Printf("Lock is held: %v\n", locked)
	}

	// 释放锁
	if err := locker.Unlock(ctx, key, token); err != nil {
		log.Fatalf("Failed to release lock: %v", err)
	}
	fmt.Println("Lock released")
}
