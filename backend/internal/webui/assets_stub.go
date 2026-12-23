//go:build !embed_web

package webui

import "io/fs"

// Assets 在默认开发与常规 go test 构建下返回空文件系统，不依赖前端构建产物。
func Assets() (fs.FS, bool) {
	return nil, false
}
