# 任务工作池

CLI → Pool → Queue/Job；提交非法任务后池仍可继续工作。

## 测试

```bash
set GOTOOLCHAIN=local
go test ./... -count=1
```
