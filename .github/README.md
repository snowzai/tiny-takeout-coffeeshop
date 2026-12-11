# Tiny Takeout 咖啡外帶

掛在桌面角落、邊工作邊經營的小視窗咖啡外帶店放置遊戲。客人自動上門、咖啡師自動出杯，偶爾點一下小費、花錢升級；記得進貨，原料用完就會休息。

<p align="center"><img src="screenshot.png" width="320" alt="遊戲畫面：店面、咖啡師與排隊的客人，下方是升級清單"></p>

## 下載

到 **[最新版本](https://github.com/snowzai/tiny-takeout-coffeeshop/releases/latest)** 下載對應的檔案：

| 系統 | 檔案 |
| :--- | :--- |
| Windows 10 / 11（64 位元） | `TinyTakeout-版本-windows-x64.zip` |
| macOS 11 以上（Apple 晶片與 Intel 通用） | `TinyTakeout-版本-macos.zip` |
| Linux（x64，需要 OpenGL） | `TinyTakeout-版本-linux-x64.tar.gz` |

不想安裝也可以直接玩 **[網頁版](https://icy-bay-09b6d8610.5.azurestaticapps.net)**（存檔在瀏覽器裡，跟桌面版不共用）。

### 第一次開啟

遊戲沒有購買程式碼簽章，作業系統會提醒一次：

- **Windows**：出現「Windows 已保護您的電腦」時，按「其他資訊」→「仍要執行」。
- **macOS**：把 `TinyTakeout.app` 拖到「應用程式」，在 App 上按右鍵 →「打開」。macOS 15 以後到「系統設定 → 隱私權與安全性」最下方按「強制打開」。
- **Linux**：解壓縮後執行 `./TinyTakeout`。

## 玩法

- 升級咖啡機、員工、行銷、定價、候位區與倉庫，依序解鎖 6 種飲品
- 「庫存」分頁一鍵進貨咖啡豆、牛奶、外帶杯；倉庫越大，放著不管越久
- 狀態列的「升級建議」會指出現在最該升哪一項
- 點客人頭上的小費泡泡、遇到上班尖峰可以多賺一些
- 關掉也會繼續營業（最多 8 小時），回來時看離線報告
- 視窗可置頂、縮成迷你條，自動存檔並保留一份備份

## 存檔位置

| 系統 | 資料夾 |
| :--- | :--- |
| Windows | `%APPDATA%\tiny-takeout-coffeeshop` |
| macOS | `~/Library/Application Support/tiny-takeout-coffeeshop` |
| Linux | `~/.config/tiny-takeout-coffeeshop` |

移除遊戲時刪掉這個資料夾即可。

## 自己編譯

需要 Go 1.26 以上（Linux 另需 [Ebitengine 的系統相依套件](https://ebitengine.org/en/documents/install.html)）。

```sh
go test ./...
go build -o TinyTakeout ./cmd/coffeeshop
```

Windows 加 `-ldflags "-H=windowsgui"` 可以不開主控台視窗。

## 授權

遊戲字型為 [Noto Sans TC](https://fonts.google.com/noto/specimen/Noto+Sans+TC)，採 SIL Open Font License 1.1，全文見 [`assets/OFL.txt`](../assets/OFL.txt)。
