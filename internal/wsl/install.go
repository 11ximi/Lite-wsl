package wsl

import (
	"context"
	"errors"
)

func (c *Client) Online(ctx context.Context) ([]Online, error) {
	s, e := c.call(ctx, false, nil, "--list", "--online")
	if e != nil {
		return nil, e
	}
	list := ParseOnline(s)
	if len(list) == 0 {
		return nil, errors.New("在线列表为空或格式无法识别")
	}
	return list, nil
}
func (c *Client) Install(ctx context.Context, name string) error {
	if e := ValidateName(name); e != nil {
		return e
	}
	list, e := c.Online(ctx)
	if e != nil {
		return e
	}
	found := false
	for _, v := range list {
		if v.Name == name {
			found = true
		}
	}
	if !found {
		return errors.New("请选择在线列表中的名称")
	}
	_, e = c.call(ctx, true, nil, "--install", "-d", name, "--no-launch")
	return e
}

// UpdateWSL 通过 web 下载源升级系统 WSL 组件本身，绕过 Microsoft Store 更新源的权限/地区限制；
// 不自动关闭发行版或重启系统。
func (c *Client) UpdateWSL(ctx context.Context) error {
	_, err := c.call(ctx, true, nil, "--update", "--web-download")
	return err
}
