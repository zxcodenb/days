# Days

待办日历 iOS app（iOS 26+）。主界面由 NSGo 渲染为 UIKit 原生视图；WidgetKit 小组件继续使用 SwiftUI。

## 功能

- 月历默认按周一开头；上滑翻到下个月，下滑翻回上个月。页边随手势卷起，短划松手会回弹；开启系统「减少动态效果」时直接切换月份。也可点年月按钮跳转。
- 日期格显示待办分类标记、农历、二十四节气、法定节假日与调休；设置中可关闭农历显示
- 清单按日期分组，使用 NSGo 虚拟列表；可切换完成状态、打开编辑并返回日历定位到该日期
- 新建、编辑和删除待办；标题、日期时间、分类、备注、本地通知提醒
- 点「＋」切到「订阅」，按分类浏览预设服务，也可用中英文名称或别名搜索。已用服务放在列表顶部；未收录的服务可以直接自定义。选择服务后改名不会影响图标。设置到期时间和可选提醒后，到期日显示服务图标或名称首字；同日多项订阅显示数量，点日期可查看全部，点记录可改期或删除。订阅不计入待办进度。
- 订阅可以手动指定到期日期和时间，也可以按开通时间加 1 个月、3 个月或 1 年计算。目标月份没有同一天时，取该月最后一天；只记录这一次到期，不会自动续订。
- 日历 / 清单 / 设置三个页面与新建入口
- TodoStore 保持现有 JSON 数据格式，保存至 `Application Support/Days/items.json`；首次启动为空清单

## 日历数据来源

- 农历、二十四节气：SPM 依赖 [6tail/lunar-swift](https://github.com/6tail/lunar-swift)（MIT），离线计算
- 订阅图标：[Simple Icons](https://github.com/simple-icons/simple-icons/tree/13.21.0)（CC0），随应用离线提供
- 法定节假日/调休：`Shared/chinese-days.json`，来自 [vsme/chinese-days](https://github.com/vsme/chinese-days)（MIT）

## 构建与运行

1. 安装 Go 1.27.5 或更新版本，并安装 Xcode（iOS target 26.0）。
2. 用 Xcode 打开 `Days.xcodeproj`，选择 `Days` scheme 与模拟器或已配对的 iPhone。
3. 构建时 Xcode 会通过 `DaysNSGo/build-embed.sh` 从锁定的 Go module 版本构建 iOS / iOS Simulator XCFramework；无需手工复制生成产物。
4. 真机运行使用项目现有 Apple Development Team 签名配置。

NSGo 的 Go 依赖由 `DaysNSGo/go.mod` 和 `DaysNSGo/go.sum` 管理。NSGo 负责 UI、交互和清单虚拟化；Swift 宿主保留 TodoStore、通知授权/排程、农历节气桥接及应用生命周期。

## 小组件（WidgetKit）

`DaysWidget` 扩展继续使用 SwiftUI，包含桌面小尺寸、桌面中尺寸、锁屏圆形、锁屏矩形与锁屏行内组件。小组件复用 `Shared/` 中的 DayCalc、ChineseCalendar、DayFormatters 和 WidgetViews。
