/*!
 * via54 UI Standard · i18n Runtime v1.1.0
 * 统一多语言：zh-CN / en-US，偏好持久化 localStorage['via54_lang']
 *
 * 用法：
 *   <script src="/brand/ui/via54-i18n.js"></script>
 *   <div data-v54-lang-host></div>                       <!-- 自动渲染语言切换 -->
 *   <h1 data-i18n="portal.title">品牌工作台</h1>          <!-- 中文为源，缺失时保留原文 -->
 *   <input data-i18n-placeholder="search.placeholder" />
 *   Via54I18n.setLang('en-US') / Via54I18n.t('common.save')
 *
 * 词典注册（二选一）：
 *   window.VIA54_I18N_DICT = { 'en-US': { 'portal.title': 'Brand Workbench' } };
 *   <script type="application/json" data-via54-dict>{ "en-US": { ... } }</script>
 *
 * 约定：品牌名（via54、via54Lab、via54MindNote 等）不翻译；中文为唯一源语言。
 */
(function (global) {
  'use strict';

  var KEY = 'via54_lang';
  var SUPPORTED = ['zh-CN', 'en-US'];
  var DEFAULT_LANG = 'zh-CN';

  var lang = DEFAULT_LANG;
  var dict = { 'zh-CN': {}, 'en-US': {} };
  var listeners = [];
  var warned = {};

  // 组件级公共词典（所有界面共用）
  var COMMON = {
    'en-US': {
      'common.light': 'Light',
      'common.dark': 'Dark',
      'common.system': 'Auto',
      'common.theme': 'Theme',
      'common.lang': 'Language',
      'common.zh': '中文',
      'common.zhNative': 'ZH',
      'common.en': 'English',
      'common.themeGroup': 'Theme switcher',
      'common.langGroup': 'Language switcher',
      'common.loading': 'Loading…',
      'common.empty': 'No data',
      'common.refresh': 'Refresh',
      'common.copy': 'Copy',
      'common.copied': 'Copied',
      'common.save': 'Save',
      'common.cancel': 'Cancel',
      'common.confirm': 'Confirm',
      'common.close': 'Close',
      'common.search': 'Search',
      'common.online': 'Online',
      'common.offline': 'Offline'
    },
    'zh-CN': {}
  };

  // 页面级词典（via54Brand：portal / nas_web_pack 界面共用，界面内联 dict 仍优先）
  var PAGE_DICT = {
    'en-US': {
        "portal.docTitle": "via54Lab Brand Workbench · Marvis × Liquid Glass HIG Workbench",
        "portal.nav.mainAria": "Primary navigation",
        "portal.nav.openMenu": "Open menu",
        "portal.nav.drawerAria": "Mobile navigation menu",
        "portal.mnav.aria": "Quick navigation",
        "portal.mnav.logos": "Logos",
        "portal.mnav.mascot": "Oracle",
        "portal.mnav.icons": "Icons",
        "nav.logos": "Tiered Logos",
        "nav.mascot": "Oracle IP",
        "nav.oracle3d": "3D Porcelain",
        "nav.icons": "26 Icons",
        "nav.cis": "7D BIS",
        "nav.logosFull": "1 · Tiered Logos & Tonal Scale",
        "nav.mascotFull": "2 · Oracle Mascot IP",
        "nav.oracle3dFull": "2b · 3D Porcelain Showroom",
        "nav.iconsFull": "3 · 26-Icon Universe Matrix",
        "nav.cisFull": "4 · Seven-Dimension BIS",
        "portal.hero.desc": "<strong>via54Lab OS · Marvis × macOS × iOS 18 Liquid Glass Brand Workbench</strong>: a dual-mode system that fuses Porcelain paper-light with Obsidian deep-space dark, featuring the Tier 2 single-line navbar lockup, 12 do/don't defenses, a 10-step Tonal scale and a 26-icon cosmic Oracle IP matrix.",
        "portal.btn.pdf": "Download PDF Handbook v5.0 (20 pages)",
        "portal.btn.md": "Markdown Handbook",
        "portal.btn.open3d": "Open 3D Oracle Interactive Gallery ↗",
        "portal.btn.turnaround": "View 3D Three-View Spec Sheet",
        "portal.btn.wallpaper": "Preview Lively Dynamic Wallpaper",
        "portal.sec1.title": "1 · Tiered Responsive Logos, 12 Defenses & 10-Step Tonal Scale",
        "portal.sec1.sub": "Use the two-line full lockup at 64px and above; the 24–48px web navbar is locked to the single-line variant. Click any swatch to copy its HEX.",
        "portal.logo.primary": "Light Primary",
        "portal.logo.glass": "Liquid Glass on Blue",
        "portal.logo.cosmic": "Cosmic Dark Primary",
        "portal.logo.ink": "1-Ink Deep Sea Black",
        "portal.logo.inkWhite": "1-Ink Pure White Knockout",
        "portal.sim.title": "Tier 2 Single-Line Navbar Live Simulator (28px–56px)",
        "portal.sim.height": "Navbar height",
        "portal.sim.matrix": "12-Point Logo Usage Do/Don't Matrix (6 DOs vs 6 DON'Ts)",
        "portal.sec2.title": "2 · Responsive Oracle IP Fitting Room (C1 / C2 / C3 × 5 States)",
        "portal.sec2.sub": "Switch construction tiers and color states to check the perfect-circle avatar and its 84px → 16px micro-legibility.",
        "portal.seg.tierAria": "Construction tier",
        "portal.seg.stateAria": "Color state",
        "portal.tier.c1": "C1 Half-Body Round Frame (default)",
        "portal.tier.c2": "C2 Big-Head Close-Up (≤48px)",
        "portal.tier.c3": "C3 Full Circular Seal (stamp)",
        "portal.state.color": "Standard Color",
        "portal.state.bw": "Pure Black & White",
        "portal.state.bw_knockout": "Reversed on Dark",
        "portal.state.line": "Spot-Free Line Art",
        "portal.state.line_white": "White Line on Dark",
        "portal.tierMeta.c1": "C1 Half-Body Round Frame Master",
        "portal.tierMeta.c2": "C2 Big-Head Close-Up Circular",
        "portal.tierMeta.c3": "C3 Full-Robe Circular Seal",
        "portal.stateMeta.color": "Standard Color",
        "portal.stateMeta.bw": "Pure Black & White",
        "portal.stateMeta.bw_knockout": "Knockout on Dark",
        "portal.stateMeta.line": "Spot-Free Even Line Art",
        "portal.stateMeta.line_white": "Pure White Line on Dark",
        "portal.mascot.kFile": "File: ",
        "portal.mascot.kSvg": "SVG: ",
        "portal.mascot.kPng": "256px PNG: ",
        "portal.mascot.kIco": "Windows ICO: ",
        "portal.sec3.title": "2b · 3D Porcelain Blind-Box Oracle, Dynamic Avatars & Lively Wallpaper",
        "portal.sec3.sub": "Keeping the V1 minimalist DNA, a Marvis Liquid Glass carousel showcases the 3D porcelain renders and all-channel dynamic avatar assets.",
        "portal.carousel.prev": "Previous slide",
        "portal.carousel.next": "Next slide",
        "portal.carousel.dots": "Carousel indicators",
        "portal.carousel.slide": "Slide",
        "portal.c3d.front": "Idle Front · 3D Porcelain",
        "portal.c3d.cosmic": "Dynamic Avatar · Cosmic Orb",
        "portal.c3d.float": "Dynamic Avatar · Floating Blink",
        "portal.c3d.idle30": "30fps transparent all-channel loop",
        "portal.c3d.darkCircle": "Deep-Space Circular Avatar Frame",
        "portal.c3d.channels": "Fits WeChat / GitHub / Discord",
        "portal.c3d.magic": "Spatial Fold Ring · Casting State",
        "portal.sec4.title": "3 · Full Matrix of 26 “Cosmic Oracle IP × Function Prop” App Icons",
        "portal.sec4.sub": "Porcelain-glass superellipse containers blending the V1 Oracle with nebula / wormhole / crystal-ball / celestial-armillary imagery; the full set exports to SVG / PNG / ICO.",
        "portal.fam.all": "All (26)",
        "portal.fam.core": "Core Platform (5)",
        "portal.fam.science": "Science & Medical (4)",
        "portal.fam.creative": "Creative Growth (4)",
        "portal.fam.agent": "Agents (5)",
        "portal.fam.ops": "Data & Collaboration (6)",
        "portal.fam.notes": "Notes & Ideas (2)",
        "portal.size.label": "Size",
        "portal.search.placeholder": "Search tool name or anchor...",
        "portal.sec5.title": "4 · Seven-Dimension CIS / BIS Identity System at a Glance",
        "portal.sec5.sub": "For the full verbal guidelines, the 20-page print-ready PDF standard and the all-platform integration guide, see <code>docs/via54Lab_BIS_CIS_Handbook.md</code>.",
        "portal.pillar.cis.title": "CIS & MI · Mind Identity",
        "portal.pillar.cis.desc": "<b>Scalable Automation Lab</b>: anchored in deterministic engineering and local sovereignty, the A1 “54/SA” optical-calibration ribbon symbolizes spatial folding, while the 2D/3D Oracle carries the Eastern-intellect companion persona, backed by a complete Brand Voice matrix.",
        "portal.pillar.vi.title": "VI & VIS · Visual Identity",
        "portal.pillar.vi.desc": "Four-tier responsive logo, 12 Do/Don't red lines, a 10-step Tonal scale (50–950), 8pt spacing and SF Pro Display/Text type-scale specs.",
        "portal.pillar.bi.title": "BI & BIS · Behavior Identity",
        "portal.pillar.bi.desc": "<code>via54&lt;PascalCase&gt;</code> repository contract, bilingual README, zero-telemetry defaults, diff-redaction gatekeeping and end-to-end empirical validation.",
        "portal.pillar.si.title": "SI & SIS · Spatial Identity",
        "portal.pillar.si.desc": "Workstation × NAS (<code>10.0.0.197</code>) unified <code>via54Lab</code> naming, <code>via54.net</code> boundary isolation and 5000K lab lighting specs.",
        "portal.pillar.ai.title": "AI & AIS · Audio & Agent Identity",
        "portal.pillar.ai.desc": "&lt;280ms crystal four-note set (C6→G6 / E6 / A4 / F4→D4); every MCP/Bot declares <code>via54Lab</code> and switches between the C1/C2 avatars.",
        "portal.pillar.ei.title": "EI & EIS · Environment Experience Identity",
        "portal.pillar.ei.desc": "Porcelain Light (#F5F6F8) × Obsidian Dark (#111215) dual-mode WCAG contrast, Apple Liquid Glass and Spring easing.",
        "portal.pillar.pi.title": "PI & PIS · Product & Merchandise Identity",
        "portal.pillar.pi.desc": "26-icon cosmic Oracle IP superellipse matrix, PVC work badge (CR80), 900×400mm precision desk mat, die-cut waterproof stickers and anodized aluminum 1-Ink etching.",
        "portal.toast.copied": "Copied",
        "portal.toast.tonal": "Copied tonal step",
        "portal.toast.hex": "Copied hex",
        "portal.swatch.midnightNavy": "A1 Midnight Navy",
        "portal.swatch.signalBlue": "Core Signal Blue",
        "portal.swatch.skyAzure": "Highlight Sky Blue",
        "portal.swatch.electricCyan": "Fold-Wing Cyan",
        "portal.swatch.porcelainBg": "Marvis Light Canvas",
        "portal.swatch.obsidianDark": "Marvis Dark Canvas",
        "portal.swatch.bioTeal": "Science & Medical Accent",
        "portal.swatch.solarAmber": "HIG Alert Amber",
        "portal.tool.via54download": "Multi-connection media download engine",
        "portal.tool.via54hub": "Desktop smart-device hub",
        "portal.tool.via54home": "Unified smart-home console",
        "portal.tool.mindnote-app": "Mind-map & doc two-way workbench",
        "portal.tool.via54kb": "Sovereign multi-hop knowledge base",
        "portal.tool.via54sciforge": "Fully autonomous research engine",
        "portal.tool.via54scholabot": "Academic deep-dive & literature engine",
        "portal.tool.via54medit": "Evidence-based medical literature router",
        "portal.tool.via54medslide": "Evidence-based medical slide engine",
        "portal.tool.via54design": "Visual & narrative design engine",
        "portal.tool.via54adideahub": "Ad creative & language alchemy",
        "portal.tool.via54socialroi": "Social ROI monitoring workbench",
        "portal.tool.via54socialroipro": "Social full-funnel flagship",
        "portal.tool.via54plugin": "Multi-client plugin workspace",
        "portal.tool.via54skills": "Cross-agent skill matrix",
        "portal.tool.via54algo": "Deterministic routing intelligence core",
        "portal.tool.via54agy": "IDE localization & full-automation suite",
        "portal.tool.via54hermes": "Hermes ops & gateway stack",
        "portal.tool.via54report": "Automated report filing & proofreading",
        "portal.tool.via54larkgroups": "Feishu local offline archive",
        "portal.tool.via54larkfix": "Feishu integration repair stack",
        "portal.tool.via54crawler": "In-the-wild social data collection",
        "portal.tool.via54github": "GitHub sync & redaction guard",
        "portal.tool.tma-online-table": "Online collaborative config tables",
        "portal.tool.via54idea": "Idea capsules & thought archive",
        "portal.tool.notebook": "Daily dev notes & essays",
        "nas.docTitle": "via54Lab NAS · Scalable Automation Lab Local Sovereignty Hub",
        "nas.theme.toggle": "Dark / Light",
        "nas.hero.title": "via54Lab NAS Local Sovereignty Hub",
        "nas.hero.desc": "Compute-first, storage-second dual-core architecture: fully hosted Git code, lossless audio-video, S.M.A.R.T. array monitoring, sovereign file sync and the v5.0 brand asset library.",
        "nas.kpi.services": "Online sovereign services",
        "nas.kpi.node": "LAN dedicated fixed node",
        "nas.kpi.bis": "BIS visual protocol",
        "nas.filter.all": "All services (9)",
        "nas.filter.infra": "System Ops",
        "nas.filter.media": "AV & Music",
        "nas.filter.dev": "R&D & Brand",
        "nas.search.placeholder": "Filter services by name, feature or port...",
        "nas.svc.dsm.name": "Synology DSM Console",
        "nas.svc.dsm.desc": "Storage pools, Btrfs snapshots and system ops",
        "nas.svc.jellyfin.name": "Jellyfin Private Cinema",
        "nas.svc.jellyfin.desc": "Hardware-transcoding home media center",
        "nas.svc.navidrome.name": "Navidrome Private Music Library",
        "nas.svc.navidrome.desc": "Lossless Hi-Res streaming library",
        "nas.svc.gitea.desc": "Private local code mirror and backup",
        "nas.svc.scrutiny.name": "Scrutiny Drive Health Board",
        "nas.svc.scrutiny.desc": "S.M.A.R.T. lifespan and temperature monitoring",
        "nas.svc.beszel.name": "Beszel Resource & Container Monitor",
        "nas.svc.beszel.desc": "Real-time CPU / memory / Docker telemetry",
        "nas.svc.syncthing.name": "Syncthing Sovereign Sync",
        "nas.svc.syncthing.desc": "End-to-end encrypted cross-device file sync",
        "nas.svc.folia.name": "Folia Music Aggregation Gateway",
        "nas.svc.folia.desc": "Multi-source library aggregation and lyric sync",
        "nas.svc.brand.name": "via54Lab Brand Asset Center",
        "nas.svc.brand.desc": "v5.0 full logo set / 26 icons / 20-page PDF"
    }
  };

  function normalize(l) {
    if (!l) return DEFAULT_LANG;
    var v = String(l).toLowerCase();
    if (v.indexOf('zh') === 0) return 'zh-CN';
    if (v.indexOf('en') === 0) return 'en-US';
    return DEFAULT_LANG;
  }

  function readLang() {
    try {
      var v = global.localStorage.getItem(KEY);
      return v ? normalize(v) : normalize(global.document.documentElement.getAttribute('lang') || DEFAULT_LANG);
    } catch (e) {
      return DEFAULT_LANG;
    }
  }

  function writeLang(l) {
    try {
      global.localStorage.setItem(KEY, l);
    } catch (e) { /* 忽略 */ }
  }

  function mergeDict() {
    var found = global.VIA54_I18N_DICT;
    if (found && typeof found === 'object') {
      for (var l in found) {
        if (!Object.prototype.hasOwnProperty.call(found, l)) continue;
        var key = normalize(l);
        dict[key] = dict[key] || {};
        for (var k in found[l]) {
          if (Object.prototype.hasOwnProperty.call(found[l], k)) dict[key][k] = found[l][k];
        }
      }
    }
    var nodes = global.document.querySelectorAll('script[type="application/json"][data-via54-dict]');
    for (var i = 0; i < nodes.length; i++) {
      try {
        var data = JSON.parse(nodes[i].textContent || '{}');
        for (var lg in data) {
          if (!Object.prototype.hasOwnProperty.call(data, lg)) continue;
          var lk = normalize(lg);
          dict[lk] = dict[lk] || {};
          for (var kk in data[lg]) {
            if (Object.prototype.hasOwnProperty.call(data[lg], kk)) dict[lk][kk] = data[lg][kk];
          }
        }
      } catch (e) { /* 非法 JSON 忽略 */ }
    }
    var pd = PAGE_DICT['en-US'];
    for (var pk in pd) {
      if (Object.prototype.hasOwnProperty.call(pd, pk) && dict['en-US'][pk] === undefined) {
        dict['en-US'][pk] = pd[pk];
      }
    }
    var cl = COMMON['en-US'];
    for (var ck in cl) {
      if (Object.prototype.hasOwnProperty.call(cl, ck) && dict['en-US'][ck] === undefined) {
        dict['en-US'][ck] = cl[ck];
      }
    }
  }

  function t(key, vars) {
    var pack = dict[lang] || {};
    var out = pack[key];
    if (out === undefined) {
      if (lang !== 'zh-CN' && !warned[key]) {
        warned[key] = 1;
        if (global.console && console.debug) console.debug('[via54-i18n] 缺少译文: ' + key + ' @ ' + lang);
      }
      return null;
    }
    if (vars) {
      out = String(out).replace(/\{(\w+)\}/g, function (m, name) {
        return vars[name] !== undefined ? vars[name] : m;
      });
    }
    return out;
  }

  function tr(key, fallback) {
    var v = t(key);
    return v === null ? (fallback !== undefined ? fallback : key) : v;
  }

  // 原文缓存：中文为源语言，词条缺失时回退到节点首次渲染的原始内容
  var origStore = (typeof WeakMap === 'function') ? new WeakMap() : null;

  function origFor(el) {
    if (!origStore) return null;
    var o = origStore.get(el);
    if (!o) {
      o = { text: el.textContent, html: el.innerHTML, attrs: {} };
      origStore.set(el, o);
    }
    return o;
  }

  function applyNode(el) {
    var o = origFor(el);

    var key = el.getAttribute('data-i18n');
    if (key) {
      var v = t(key);
      el.textContent = (v !== null) ? v : (o ? o.text : el.textContent);
    }

    var htmlKey = el.getAttribute('data-i18n-html');
    if (htmlKey) {
      var hv = t(htmlKey);
      if (hv !== null) el.innerHTML = hv;
      else if (o) el.innerHTML = o.html;
    }

    var pairs = [
      ['data-i18n-placeholder', 'placeholder'],
      ['data-i18n-title', 'title'],
      ['data-i18n-aria-label', 'aria-label'],
      ['data-i18n-value', 'value'],
      ['data-i18n-content', 'content']
    ];
    for (var i = 0; i < pairs.length; i++) {
      var k = el.getAttribute(pairs[i][0]);
      if (!k) continue;
      var name = pairs[i][1];
      if (o && o.attrs[name] === undefined) o.attrs[name] = el.getAttribute(name);
      var val = t(k);
      if (val !== null) {
        el.setAttribute(name, val);
      } else if (o && o.attrs[name] !== undefined && o.attrs[name] !== null) {
        el.setAttribute(name, o.attrs[name]);
      }
    }
  }

  function apply(root) {
    var scope = root || global.document;
    var nodes = scope.querySelectorAll('[data-i18n],[data-i18n-html],[data-i18n-placeholder],[data-i18n-title],[data-i18n-aria-label],[data-i18n-value],[data-i18n-content]');
    for (var i = 0; i < nodes.length; i++) applyNode(nodes[i]);
  }

  function syncControls() {
    var btns = global.document.querySelectorAll('[data-v54-lang-set]');
    for (var i = 0; i < btns.length; i++) {
      var active = normalize(btns[i].getAttribute('data-v54-lang-set')) === lang;
      btns[i].classList.toggle('is-active', active);
      btns[i].setAttribute('aria-pressed', active ? 'true' : 'false');
    }
  }

  function buildControls(host) {
    if (host.getAttribute('data-v54-ready') === '1') {
      host.innerHTML = '';
    }
    host.setAttribute('data-v54-ready', '1');
    host.classList.add('v54-ui-seg');
    host.setAttribute('role', 'group');
    host.setAttribute('aria-label', tr('common.langGroup', 'Language switcher'));

    var items = [
      { lang: 'zh-CN', text: 'ZH' },
      { lang: 'en-US', text: 'EN' }
    ];
    var frag = global.document.createDocumentFragment();
    for (var i = 0; i < items.length; i++) {
      (function (it) {
        var btn = global.document.createElement('button');
        btn.type = 'button';
        btn.className = 'v54-ui-seg-btn';
        btn.setAttribute('data-v54-lang-set', it.lang);
        btn.setAttribute('aria-pressed', 'false');
        btn.textContent = it.text;
        btn.addEventListener('click', function () {
          setLang(it.lang);
        });
        frag.appendChild(btn);
      })(items[i]);
    }
    host.appendChild(frag);
    syncControls();
  }

  function init() {
    mergeDict();
    lang = readLang();
    global.document.documentElement.setAttribute('lang', lang);
    apply();
    var hosts = global.document.querySelectorAll('[data-v54-lang-host]');
    for (var i = 0; i < hosts.length; i++) buildControls(hosts[i]);
    syncControls();
    // 初始化同样广播，确保晚加载/早加载的主题控件文案与当前语言一致
    try {
      global.dispatchEvent(new CustomEvent('via54:langchange', { detail: { lang: lang, initial: true } }));
    } catch (e) { /* 忽略 */ }
  }

  function setLang(l) {
    var next = normalize(l);
    if (SUPPORTED.indexOf(next) === -1) next = DEFAULT_LANG;
    lang = next;
    writeLang(next);
    global.document.documentElement.setAttribute('lang', next);
    apply();
    syncControls();
    for (var i = 0; i < listeners.length; i++) {
      try {
        listeners[i]({ lang: lang });
      } catch (e) { /* 忽略单个订阅者异常 */ }
    }
    try {
      global.dispatchEvent(new CustomEvent('via54:langchange', { detail: { lang: lang } }));
    } catch (e) { /* 忽略 */ }
    return lang;
  }

  global.Via54I18n = {
    version: '1.1.0',
    supported: SUPPORTED.slice(),
    getLang: function () { return lang; },
    setLang: setLang,
    t: tr,
    has: function (key) { return t(key) !== null; },
    register: function (l, pack) {
      var key = normalize(l);
      dict[key] = dict[key] || {};
      for (var k in pack) {
        if (Object.prototype.hasOwnProperty.call(pack, k)) dict[key][k] = pack[k];
      }
      apply();
    },
    apply: apply,
    subscribe: function (fn) {
      if (typeof fn !== 'function') return function () {};
      listeners.push(fn);
      return function () {
        var idx = listeners.indexOf(fn);
        if (idx > -1) listeners.splice(idx, 1);
      };
    }
  };

  if (global.document.readyState === 'loading') {
    global.document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})(window);
