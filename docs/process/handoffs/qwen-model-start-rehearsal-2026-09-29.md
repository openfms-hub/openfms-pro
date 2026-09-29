# Qwen 指定模型启动演练 Handoff

| 字段       | 值                                        |
| ---------- | ----------------------------------------- |
| 状态       | 审核通过                                  |
| 负责人     | Qwen Code（实现者）                       |
| 接收者     | 人工审核者 / 集成负责人                   |
| 创建日期   | 2026-09-29                                |

---

## 基线提交

- **短 hash：** `2f2a0fa`
- **标题：** `docs: record qwen v1.88 readonly map rehearsal`
- **分支：** `main`
- **持久 worktree：** `/Users/honsen/works/openfms-v2`（本轮在主线工作区完成，未创建独立专项 worktree）

---

## 启动命令事实

本轮通过 Herdr 启动 Qwen agent 并通过原生参数指定模型：

```bash
herdr agent start qwen37_map \
  --kind qwen \
  --pane wE:pE \
  --timeout 60000 \
  -- \
  --model qwen3.7-plus
```

`--` 之后的参数由 Herdr 原样传递给 Qwen CLI，不经过 Herdr 自身解析。

---

## 启动验证事实

- Herdr 返回的 argv 为：`qwen`, `--model`, `qwen3.7-plus`
- 这验证了启动参数已通过 Herdr 正确传递给 Qwen CLI 进程
- **不等同于**远端供应商（DashScope / 模型服务）实际使用了 `qwen3.7-plus` 模型的外部审计；模型路由的最终确认需查看供应商侧日志或响应头

---

## 本轮变更范围与非目标

### 变更范围

- 新增本 handoff 文件（唯一变更）

### 非目标

- 不涉及业务代码修改
- 不涉及协议、网关、模拟器变更
- 不涉及 UI 或前端变更
- 不涉及文档蓝图或契约更新

---

## Docker / 数据影响

- **无影响**：本轮未构建、未启动、未修改任何 Docker 镜像或容器
- **数据影响**：无数据库迁移、无 Redis 操作、无卷变更

---

## 工作区状态

| 文件 | 状态 |
|------|------|
| `docs/process/handoffs/qwen-model-start-rehearsal-2026-09-29.md` | 新增，未跟踪 |

其余工作区文件无变更。

---

## 已知限制

1. **不运行 Docker** — 本轮未启动任何容器
2. **不改业务代码** — 仅新增 handoff 文档
3. **不提交** — 未执行 `git commit`，变更停留在未跟踪状态
4. **不读取其他 Agent 终端输出** — 未查看 Herdr 其他 pane 或 agent 的运行时输出

---

## 下一步及所需授权

| 步骤 | 所需授权 |
|------|----------|
| 审核本 handoff 内容准确性 | 人工审核 |
| 将 `--model` 参数模式纳入多 Agent 协作文档 | 文档维护者确认 |
| 在后续演练中验证远端模型路由（供应商日志/响应头） | 运维 / 基础设施访问权限 |
| 提交本 handoff 文件 | 主协调者审核通过后本地提交 |

---

## 主协调者审核结论

审核通过。Herdr 启动结果记录了 `argv=["qwen","--model","qwen3.7-plus"]`，可证明模型参数已传递给 Qwen CLI；文件也明确说明这不等同于供应商侧模型路由审计。主协调者仅修正了持久 worktree 表述，并将状态更新为审核通过。
