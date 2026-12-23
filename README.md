# Days

SwiftUI 待办日历 app（iOS 26+），月历格子 + 当天待办列表的玻璃拟态风格。

## 功能

- 月历网格（周一开头）：有事项的日期高亮并显示分类圆点，点击日期切换下方待办；左右滑动网格切换上/下月
- 当天待办卡片：新建 / 编辑 / 删除 / 勾选完成，长按可快捷完成或删除
- 待办字段：标题、日期时间、分类（工作/生活/学习/运动/健康/其他）、备注、本地通知提醒
- 「年」按钮或月份标题：年份切换 + 12 个月快速跳转 + 回到今天
- 底部悬浮栏：日历 / 清单 / 设置三个页面 + 新建按钮
- 清单页（卡片式）：叠放主卡片展示待办，可左右滑动切换上一条/下一条（拖动与切换带轻微震动反馈），7 天刻度尺切换日期，奶油面板含月度统计、已完成/待完成分栏条、今天/接下来双色统计卡，下方按日期分组列出全部待办
- 设置页：开关「在格子上显示农历」，关闭后格子只保留节气与节假日信息，选择持久化到 UserDefaults
- 数据以 JSON 持久化到 Application Support/Days/items.json；首次启动写入当前月份的演示数据
- 日历格子显示农历日、二十四节气、法定节假日与调休（「休」/「班」徽标），当天标题显示农历与节假日/节气

## 日历数据来源

- 农历、二十四节气：SPM 依赖 [6tail/lunar-swift](https://github.com/6tail/lunar-swift)（MIT），离线计算，无需更新数据
- 法定节假日/调休：`Days/Resources/chinese-days.json`，来自 [vsme/chinese-days](https://github.com/vsme/chinese-days)（MIT）
  - 每年国务院公布新一年安排后更新数据文件：替换为最新 [chinese-days.json](https://cdn.jsdelivr.net/npm/chinese-days/dist/chinese-days.json)，重新构建即可

## 运行

1. 用 Xcode 打开 `Days.xcodeproj`
2. 选择 `Days` scheme 与模拟器/真机运行
3. 真机运行需在 target 的 Signing & Capabilities 里选择自己的 Team

无第三方依赖。提醒使用系统本地通知，首次开启开关时会请求通知权限。

## 小组件（WidgetKit）

`DaysWidget` 扩展（嵌入主 app）提供 5 种组件，数据与主 app 离线同源（lunar-swift + chinese-days.json），不依赖待办数据（免费签名可用）：

- 桌面小尺寸：当月月历（今日蓝底高亮，节气蓝点、节假日橙点）
- 桌面中尺寸：左月历 + 右今日（日期、星期、农历、节气/节假日徽标）
- 锁屏矩形（accessoryRectangular）：日期 + 农历/节气/节假日
- 锁屏行内（accessoryInline）：一行日期 + 农历/节气/节假日
- 锁屏圆形（accessoryCircular）：日期数字 + 节气/节假日/星期

共享代码在 `Shared/`（DayCalc、ChineseCalendar、DayFormatters、WidgetViews），同时编入 app 与 widget target。
