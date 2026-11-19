# 交付前运行一致性检查

**状态:** Active
**目的:** 防止代码、远程仓库、Docker 运行实例和用户入口显示不同版本。

交付不能只看 Git 提交、容器 `healthy` 或前端构建成功。必须确认四层身份一致：

1. 根目录 `VERSION`、当前提交和工作树状态。
2. 当前分支与 `origin` 对应分支一致。
3. `deploy` 栈的 Backend、Gateway、Redis、TimescaleDB、Frontend 已运行且就绪。
4. 通过用户访问入口检查 Backend readiness、前端实际 bundle 中的版本/commit，以及真实登录流程。

## 执行

在主仓库干净工作树中运行：

```sh
OPENFMS_BUILD_COMMIT="$(git rev-parse --short=12 HEAD)" \
docker compose -p deploy -f deploy/docker-compose.yml up -d --build frontend backend gateway
./scripts/check-delivery.sh
```

如果不是默认演示账号，通过环境变量传入已有测试账号：

```sh
DELIVERY_USERNAME='...' DELIVERY_PASSWORD='...' ./scripts/check-delivery.sh
```

脚本不会修改数据库、volume 或用户数据；它只读 Git、Docker 状态，并向本机登录接口发送一次登录请求。不要把真实生产密码写入脚本、文档或 Git。

## 结果解释

- `source identity`：源码版本、提交和远程分支一致。
- `running frontend identity`：浏览器实际下载的前端 bundle 含同一版本和 commit；若失败，说明运行镜像未按当前提交重建或仍在提供旧缓存。
- SPA 入口 `index.html` 必须禁止缓存；带 hash 的 JS/CSS 可以长期缓存。部署后若页面仍显示旧身份，先强制刷新，再检查入口响应头和 bundle 内容。
- `same-origin login succeeded`：从用户入口验证了 Nginx/API 代理、账号和认证链路。
- Backend readiness 失败、登录返回 502/503 等服务问题不能显示为“用户名或密码错误”；应先查看前端代理和 Backend 日志。

## 交付记录

交付说明必须分别记录：实现提交、审核结论、合并 main、远程推送、Docker 重建、交付脚本结果和浏览器人工验收。任何一项未执行，都标为“未验证”，不能写成整体完成。

前端页面显示 `VERSION · build <commit>`，因此产品或人工验收可以直接把页面看到的身份与交付记录对照。专项 worktree 不得直接作为共享 `deploy` 栈的版本证据；必须从准备交付的主线提交重建并执行脚本。
