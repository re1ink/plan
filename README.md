## plan

自用任务管理工具, 技术栈:

- 界面: fyne
- 数据库: sqlite + gorm

## project struct

- assets: 应用图片资源
- bin: 可执行文件输出路径
- cmd: 程序运行入口
- dal: 数据访问控制层
- etc: 配置
- svc: 运行时上下文
- ui: 应用页面和按钮回调方法

## how to build

```shell
cd cmd
fyne package -os windows -icon ../assets/icons/icon.png -exe ../bin/plan.exe
```