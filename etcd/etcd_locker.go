package etcd

import (
	"context"
	"errors"
	"time"

	dlm "github.com/heytom-labs/heytom-dlm"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
)

// EtcdLocker 基于etcd实现的分布式锁
type EtcdLocker struct {
	client *clientv3.Client
	// 存储session和mutex的映射
	sessions map[string]*sessionInfo
}

type sessionInfo struct {
	session *concurrency.Session
	mutex   *concurrency.Mutex
	leaseID clientv3.LeaseID
}

// NewEtcdLocker 创建etcd分布式锁实例
func NewEtcdLocker(client *clientv3.Client) *EtcdLocker {
	return &EtcdLocker{
		client:   client,
		sessions: make(map[string]*sessionInfo),
	}
}

// Lock 获取锁
func (e *EtcdLocker) Lock(ctx context.Context, key string, ttl time.Duration, waitTimeout time.Duration) (dlm.LockToken, error) {
	// 创建session和lease
	session, err := concurrency.NewSession(e.client, concurrency.WithTTL(int(ttl.Seconds())))
	if err != nil {
		return "", err
	}

	mutex := concurrency.NewMutex(session, key)

	// 创建带超时的context
	lockCtx, cancel := context.WithTimeout(ctx, waitTimeout)
	defer cancel()

	// 尝试获取锁
	if err := mutex.Lock(lockCtx); err != nil {
		session.Close()
		if errors.Is(err, context.DeadlineExceeded) {
			return "", dlm.ErrLockFailed
		}
		return "", err
	}

	// 生成token并存储session信息
	token := dlm.LockToken(generateToken())
	e.sessions[string(token)] = &sessionInfo{
		session: session,
		mutex:   mutex,
		leaseID: session.Lease(),
	}

	return token, nil
}

// Unlock 释放锁
func (e *EtcdLocker) Unlock(ctx context.Context, key string, token dlm.LockToken) error {
	info, ok := e.sessions[string(token)]
	if !ok {
		return dlm.ErrInvalidToken
	}

	// 释放锁
	if err := info.mutex.Unlock(ctx); err != nil {
		return err
	}

	// 关闭session
	if err := info.session.Close(); err != nil {
		return err
	}

	// 清理映射
	delete(e.sessions, string(token))

	return nil
}

// Refresh 刷新锁的过期时间
func (e *EtcdLocker) Refresh(ctx context.Context, key string, token dlm.LockToken, ttl time.Duration) error {
	info, ok := e.sessions[string(token)]
	if !ok {
		return dlm.ErrInvalidToken
	}

	// 刷新lease
	_, err := e.client.KeepAliveOnce(ctx, info.leaseID)
	if err != nil {
		return dlm.ErrRefreshFailed
	}

	return nil
}

// IsLocked 检查锁是否被持有
func (e *EtcdLocker) IsLocked(ctx context.Context, key string) (bool, error) {
	resp, err := e.client.Get(ctx, key)
	if err != nil {
		return false, err
	}
	return len(resp.Kvs) > 0, nil
}

// LockAndExecute 获取锁后自动执行回调函数，执行完成后自动释放锁
func (e *EtcdLocker) LockAndExecute(ctx context.Context, key string, ttl time.Duration, waitTimeout time.Duration, callback func(ctx context.Context) error) error {
	// 获取锁
	token, err := e.Lock(ctx, key, ttl, waitTimeout)
	if err != nil {
		return err
	}

	// 确保释放锁
	defer func() {
		unlockCtx := context.Background()
		if err := e.Unlock(unlockCtx, key, token); err != nil {
			// 记录错误但不影响回调的返回值
		}
	}()

	// 执行回调
	return callback(ctx)
}
