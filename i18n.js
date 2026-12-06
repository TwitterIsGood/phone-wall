/* Phone Wall UI strings and locale resolution.
 *
 * To add a language, add an entry to LOCALES with the same keys as `en` and
 * give it a native `name`. Nothing else is required: the language menu, the
 * `?lang=` override and the Auto option all read from this object.
 *
 * Resolution order: ?lang= > localStorage > browser languages > English.
 * `Auto` follows the browser; a concrete choice is remembered.
 */
(function () {
  const LOCALES = {
    en: {
      name: "English",
      strings: {
        title: "Phone Wall",
        gridTitle: "Phone Wall · Grid",
        language: "Language",
        auto: "Auto",
        single: "Single view",
        grid: "Grid",
        back: "← Back",
        recents: "Recents",
        home: "Home",
        enter: "Enter",
        wake: "Wake",
        rename: "✎ Rename",
        type: "Type",
        typePlaceholder: "type text…",
        openSingle: "Open single view",
        gridSubtitle: "every tile is independently controllable",
        typingHint: "click a tile to type; Ctrl+V pastes",
        typingTo: "Typing to {name} — Ctrl+V to paste",
        pickTileFirst: "Click a tile first, then paste",
        keyboard: "⌨ Keyboard",
        connectingMsg: "Connecting to {name} …",
        reconnectingMsg: "Reconnecting to {name} …",
        streamStalled: "Stream stalled — reconnecting…",
        detectingMsg: "Checking {name} …",
        offlineMsg: "Device disconnected: {name}\nCheck the USB cable or hub",
        renamePrompt: "Display name (leave empty to reset):",
        insecure: "This origin is not a secure context, so only the low-quality fallback works. Open",
        noDevices: "No devices found. Connect a phone over USB with debugging enabled, or create devices.json.",
        onlineCount: "{online}/{total} online",
        wakeAll: "Wake all",
        wokeAll: "Sent wake signal to all devices",
        stageWake: "Waking device…",
        stageRender: "Rendering HD keyframe…",
        pausedTitle: "Stream paused",
        pausedSub: "Video stream interrupted",
        offlineTitle: "Device disconnected",
        offlineSub: "Check USB cable or hub",
        reconnectBtn: "Reconnect",
        resumeBtn: "Resume",
        send: "Send",
        cancel: "Cancel",
        save: "Save",
        imeTapToType: "Input field active · Tap for keyboard",
        liveTyping: "Keyboard active · Type directly",
        collapseDock: "Hide controls",
        expandDock: "Show controls",
        httpsHint: "HTTP LAN mode uses live snapshots. For 60fps H.264 hardware decoding, open"
      }
    },
    "zh-CN": {
      name: "简体中文",
      strings: {
        title: "手机墙",
        gridTitle: "手机墙 · 平铺",
        language: "语言",
        auto: "自动",
        single: "单屏",
        grid: "平铺",
        back: "← 返回",
        recents: "后台",
        home: "主页",
        enter: "回车",
        wake: "唤醒",
        rename: "✎ 改名",
        type: "输入",
        typePlaceholder: "输入文字…",
        openSingle: "打开单屏",
        gridSubtitle: "每个画面独立控制",
        typingHint: "点画面后用键盘输入 / Ctrl+V 粘贴",
        typingTo: "键盘输入 → {name}（Ctrl+V 粘贴）",
        pickTileFirst: "先点一个画面，再粘贴",
        keyboard: "⌨ 键盘",
        connectingMsg: "正在连接 {name} …",
        reconnectingMsg: "正在重连 {name} …",
        streamStalled: "断流，重连中…",
        detectingMsg: "正在检测 {name} …",
        offlineMsg: "设备已断开：{name}\n请检查 USB 线 / USB 拓展坞",
        renamePrompt: "设备显示名称（留空恢复默认）：",
        insecure: "当前地址不是安全上下文，只能回退低清画面。请改用",
        noDevices: "没有检测到设备。用 USB 连接手机并开启 USB 调试，或创建 devices.json。",
        onlineCount: "{online}/{total} 在线",
        wakeAll: "唤醒全部",
        wokeAll: "已向所有设备发送唤醒指令",
        stageWake: "正在唤醒设备…",
        stageRender: "正在渲染高清首帧…",
        pausedTitle: "画面已暂停",
        pausedSub: "视频流连接中断",
        offlineTitle: "未连接设备",
        offlineSub: "请检查 USB 数据线或拓展坞",
        reconnectBtn: "重新连接",
        resumeBtn: "恢复连接",
        send: "发送",
        cancel: "取消",
        save: "保存",
        imeTapToType: "检测到输入框 · 点击唤起键盘",
        liveTyping: "键盘已激活 · 直接打字实时同步",
        collapseDock: "收起控制栏",
        expandDock: "展开控制栏",
        httpsHint: "当前为局域网 HTTP 实时截图流；如需开启 60fps 硬件解码，请打开"
      }
    },
    ja: {
      name: "日本語",
      strings: {
        title: "Phone Wall",
        gridTitle: "Phone Wall · グリッド",
        language: "言語",
        auto: "自動",
        single: "単一表示",
        grid: "グリッド",
        back: "← 戻る",
        recents: "最近",
        home: "ホーム",
        enter: "Enter",
        wake: "スリープ解除",
        rename: "✎ 名前変更",
        type: "入力",
        typePlaceholder: "テキストを入力…",
        openSingle: "単一表示を開く",
        gridSubtitle: "各タイルを個別に操作できます",
        typingHint: "タイルをクリックして入力 / Ctrl+V で貼り付け",
        typingTo: "{name} に入力中 — Ctrl+V で貼り付け",
        pickTileFirst: "先にタイルをクリックしてから貼り付けてください",
        keyboard: "⌨ キーボード",
        connectingMsg: "{name} に接続中 …",
        reconnectingMsg: "{name} に再接続中 …",
        streamStalled: "受信が停止しました — 再接続中…",
        detectingMsg: "{name} を確認中 …",
        offlineMsg: "デバイスが切断されました：{name}\nUSB ケーブルまたはハブを確認してください",
        renamePrompt: "表示名（空欄で既定に戻す）：",
        insecure: "このオリジンは安全なコンテキストではないため、低画質のフォールバックのみ利用できます。次を開いてください",
        noDevices: "デバイスが見つかりません。USB デバッグを有効にして電話を接続するか、devices.json を作成してください。",
        onlineCount: "{online}/{total} オンライン",
        wakeAll: "すべて起動",
        wokeAll: "全デバイスにスリープ解除を送信しました",
        stageWake: "デバイスを起動中…",
        stageRender: "高画質フレームを描画中…",
        pausedTitle: "ストリーム一時停止",
        pausedSub: "映像ストリームが中断されました",
        offlineTitle: "デバイス未接続",
        offlineSub: "USB ケーブルを確認してください",
        reconnectBtn: "再接続",
        resumeBtn: "再開",
        send: "送信",
        cancel: "キャンセル",
        save: "保存",
        imeTapToType: "入力欄を検出 · タップでキーボード",
        liveTyping: "キーボード有効 · 直接入力",
        collapseDock: "コントロールを隠す",
        expandDock: "コントロールを表示",
        httpsHint: "HTTP LAN モード（スナップショット表示中）。60fps H.264 デコードには次を開いてください："
      }
    },
    vi: {
      name: "Tiếng Việt",
      strings: {
        title: "Phone Wall",
        gridTitle: "Phone Wall · Lưới",
        language: "Ngôn ngữ",
        auto: "Tự động",
        single: "Một máy",
        grid: "Lưới",
        back: "← Quay lại",
        recents: "Đa nhiệm",
        home: "Trang chủ",
        enter: "Enter",
        wake: "Đánh thức",
        rename: "✎ Đổi tên",
        type: "Nhập",
        typePlaceholder: "nhập văn bản…",
        openSingle: "Mở chế độ một máy",
        gridSubtitle: "mỗi ô được điều khiển độc lập",
        typingHint: "nhấp vào ô để gõ; Ctrl+V để dán",
        typingTo: "Đang nhập vào {name} — Ctrl+V để dán",
        pickTileFirst: "Hãy nhấp vào một ô trước rồi dán",
        keyboard: "⌨ Bàn phím",
        connectingMsg: "Đang kết nối tới {name} …",
        reconnectingMsg: "Đang kết nối lại tới {name} …",
        streamStalled: "Luồng đã dừng — đang kết nối lại…",
        detectingMsg: "Đang kiểm tra {name} …",
        offlineMsg: "Thiết bị đã ngắt kết nối: {name}\nKiểm tra cáp USB hoặc hub",
        renamePrompt: "Tên hiển thị (để trống để đặt lại):",
        insecure: "Origin này không phải là ngữ cảnh an toàn nên chỉ dùng được chế độ dự phòng chất lượng thấp. Hãy mở",
        noDevices: "Không tìm thấy thiết bị. Kết nối điện thoại qua USB với gỡ lỗi đã bật, hoặc tạo devices.json.",
        onlineCount: "{online}/{total} trực tuyến",
        wakeAll: "Đánh thức tất cả",
        wokeAll: "Đã gửi tín hiệu đánh thức tới tất cả thiết bị",
        stageWake: "Đang đánh thức thiết bị…",
        stageRender: "Đang dựng khung hình HD…",
        pausedTitle: "Luồng tạm dừng",
        pausedSub: "Kết nối luồng bị gián đoạn",
        offlineTitle: "Thiết bị ngắt kết nối",
        offlineSub: "Kiểm tra cáp USB hoặc hub",
        reconnectBtn: "Kết nối lại",
        resumeBtn: "Khôi phục",
        send: "Gửi",
        cancel: "Hủy",
        save: "Lưu",
        imeTapToType: "Phát hiện ô nhập · Chạm mở bàn phím",
        liveTyping: "Đã bật bàn phím · Gõ trực tiếp",
        collapseDock: "Ẩn điều khiển",
        expandDock: "Hiện điều khiển",
        httpsHint: "Đang dùng ảnh trực tiếp qua HTTP LAN. Để bật giải mã phần cứng 60fps, hãy mở"
      }
    }
  };

  const FALLBACK = "en";
  const STORAGE_KEY = "phoneWallLang";
  const root = typeof window !== "undefined" ? window : globalThis;
  const hasDOM = typeof document !== "undefined";
  const search = (typeof location !== "undefined" && location.search) ? location.search : "";
  const params = new URLSearchParams(search);

  function normalize(tag) {
    if (!tag) return "";
    const t = String(tag).toLowerCase();
    if (t === "zh" || t.startsWith("zh-")) return "zh-CN";
    if (t.startsWith("en")) return "en";
    if (t.startsWith("ja")) return "ja";
    if (t.startsWith("vi")) return "vi";
    return "";
  }

  function browserLang() {
    const list = (typeof navigator !== "undefined" && navigator.languages && navigator.languages.length)
      ? navigator.languages
      : [(typeof navigator !== "undefined" && navigator.language) || ""];
    for (const tag of list) {
      const code = normalize(tag);
      if (code && LOCALES[code]) return code;
    }
    return FALLBACK;
  }

  function stored() {
    try {
      return localStorage.getItem(STORAGE_KEY);
    } catch (e) {
      return null;
    }
  }

  let preference = "auto";
  let lang;

  // ?lang= wins, is persisted, and is removed from the address bar.
  const queryLang = params.get("lang");
  if (queryLang) {
    if (queryLang === "auto") {
      preference = "auto";
      lang = browserLang();
    } else {
      const code = normalize(queryLang);
      if (code && LOCALES[code]) {
        preference = code;
        lang = code;
      }
    }
    if (lang) {
      try { localStorage.setItem(STORAGE_KEY, preference); } catch (e) { /* private mode */ }
      try {
        const url = new URL(location.href);
        url.searchParams.delete("lang");
        history.replaceState(null, "", url);
      } catch (e) { /* no history or no DOM */ }
    }
  }

  if (!lang) {
    const saved = stored();
    if (saved && saved !== "auto") {
      const code = normalize(saved);
      if (code && LOCALES[code]) {
        preference = code;
        lang = code;
      }
    }
    if (!lang) {
      preference = "auto";
      lang = browserLang();
    }
  }

  function t(key, vars) {
    const table = (LOCALES[lang] && LOCALES[lang].strings) || {};
    const fallback = (LOCALES[FALLBACK] && LOCALES[FALLBACK].strings) || {};
    let value = table[key];
    if (value == null) value = fallback[key];
    if (value == null) value = key;
    if (vars) {
      value = value.replace(/\{(\w+)\}/g, (match, name) =>
        vars[name] == null ? match : String(vars[name]));
    }
    return value;
  }

  function apply(node) {
    if (!hasDOM) return;
    const scope = node || document;
    scope.querySelectorAll("[data-i18n]").forEach((el) => {
      el.textContent = t(el.getAttribute("data-i18n"));
    });
    scope.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      el.placeholder = t(el.getAttribute("data-i18n-placeholder"));
    });
    scope.querySelectorAll("[data-i18n-title]").forEach((el) => {
      el.title = t(el.getAttribute("data-i18n-title"));
    });
  }

  function mountSelect(el) {
    if (!hasDOM || !el) return;
    el.setAttribute("aria-label", t("language"));
    el.title = t("language");
    const auto = document.createElement("option");
    auto.value = "auto";
    auto.textContent = t("auto");
    el.appendChild(auto);
    Object.keys(LOCALES).forEach((code) => {
      const option = document.createElement("option");
      option.value = code;
      option.textContent = LOCALES[code].name;
      el.appendChild(option);
    });
    el.value = preference;
    el.addEventListener("change", () => setLang(el.value));
  }

  function setLang(value) {
    try { localStorage.setItem(STORAGE_KEY, value); } catch (e) { /* private mode */ }
    try {
      const url = new URL(location.href);
      url.searchParams.delete("lang");
      location.href = url.toString();
    } catch (e) {
      if (typeof location !== "undefined") location.reload();
    }
  }

  if (hasDOM) document.documentElement.lang = lang;

  root.I18N = {
    lang: lang,
    preference: preference,
    locales: LOCALES,
    normalize: normalize,
    available: Object.keys(LOCALES).map((code) => ({ code: code, name: LOCALES[code].name })),
    t: t,
    apply: apply,
    mountSelect: mountSelect,
    setLang: setLang
  };
})();
