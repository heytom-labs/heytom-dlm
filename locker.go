package dlm

import (
	"context"
	"time"
)

// LockToken 表示一个锁的令牌，用于标识和验证锁的所有权
type LockToken string

// DistributedLocker 定义分布式锁的通用接口，符合企业级标准
type DistributedLocker interface {
	// Lock 获取锁
	// 参数:
	//   ctx: 上下文，用于控制超时和取消
	//   key: 锁的键
	//   ttl: 锁的过期时间
	//   waitTimeout: 等待超时时间，超过此时间还未获取到锁则返回失败
	// 返回:
	//   token: 锁的令牌，用于后续的Unlock和Refresh操作
	//   error: 获取失败时返回错误
	Lock(ctx context.Context, key string, ttl time.Duration, waitTimeout time.Duration) (LockToken, error)

	// Unlock 释放锁
	// 参数:
	//   ctx: 上下文
	//   key: 锁的键
	//   token: 锁的令牌，用于验证锁的所有权
	// 返回:
	//   error: 释放失败时返回错误
	Unlock(ctx context.Context, key string, token LockToken) error

	// Refresh 刷新锁的过期时间，用于长时间持有的锁
	// 参数:
	//   ctx: 上下文
	//   key: 锁的键
	//   token: 锁的令牌，用于验证锁的所有权
	//   ttl: 新的过期时间
	// 返回:
	//   error: 刷新失败时返回错误
	Refresh(ctx context.Context, key string, token LockToken, ttl time.Duration) error

	// IsLocked 检查锁是否被持有
	// 参数:
	//   ctx: 上下文
	//   key: 锁的键
	// 返回:
	//   bool: 锁是否被持有
	//   error: 检查失败时返回错误
	IsLocked(ctx context.Context, key string) (bool, error)

	// LockAndExecute 获取锁后自动执行回调函数，执行完成后自动释放锁
	// 参数:
	//   ctx: 上下文
	//   key: 锁的键
	//   ttl: 锁的过期时间
	//   waitTimeout: 等待超时时间，超过此时间还未获取到锁则返回失败
	//   callback: 获取锁后执行的回调函数
	// 返回:
	//   error: 获取锁失败或回调执行失败时返回错误
	LockAndExecute(ctx context.Context, key string, ttl time.Duration, waitTimeout time.Duration, callback func(ctx context.Context) error) error
}
