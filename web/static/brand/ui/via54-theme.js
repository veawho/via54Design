/*!
 * via54 UI Standard · Theme Runtime v1.0.0
 * 统一主题运行时：light / dark / system 三态，偏好持久化 localStorage['via54_theme']
 *
 * 用法：
 *   <script src="/brand/ui/via54-theme.js"></script>
 *   <div data-v54-theme-host></div>            <!-- 自动渲染切换控件 -->
 *   Via54Theme.set('dark' | 'light' | 'system') // 编程式切换
 *   Via54Theme.subscribe(fn)                    // 主题变化回调
 *
 * 约定：颜色只允许使用 tokens（--v54-*），禁止硬编码色值。
 */
(function (global) {
  'use strict';

  var KEY = 'via54_theme';
  var MEDIA = '(prefers-color-scheme: dark)';
  var VALID = { light: 1, dark: 1, system: 1 };

  var mql = global.matchMedia ? global.matchMedia(MEDIA) : null;
  var mode = 'system';
  var listeners = [];

  function systemTheme() {
    return mql && mql.matches ? 'dark' : 'light';
  }

  function resolve(m) {
    if (m === 'light' || m === 'dark') return m;
    return systemTheme();
  }

  function readMode() {
    try {
      var v = global.localStorage.getItem(KEY);
      return VALID[v] ? v : 'system';
    } catch (e) {
      return 'system';
    }
  }

  function writeMode(m) {
    try {
      global.localStorage.setItem(KEY, m);
    } catch (e) { /* 私密模式忽略 */ }
  }

  function syncControls() {
    var btns = global.document.querySelectorAll('[data-v54-theme-set]');
    for (var i = 0; i < btns.length; i++) {
      var active = btns[i].getAttribute('data-v54-theme-set') === mode;
      btns[i].classList.toggle('is-active', active);
      btns[i].setAttribute('aria-pressed', active ? 'true' : 'false');
    }
  }

  function currentLang() {
    var v = '';
    try {
      v = global.localStorage.getItem('via54_lang') || '';
    } catch (e) { /* 私密模式忽略 */ }
    if (!v) v = global.document.documentElement.getAttribute('lang') || 'zh-CN';
    return String(v).toLowerCase();
  }

  function label(map) {
    return currentLang().indexOf('en') === 0 ? map.en : map.zh;
  }

  function buildControls(host) {
    if (host.getAttribute('data-v54-ready') === '1') return;
    host.setAttribute('data-v54-ready', '1');
    host.classList.add('v54-ui-seg');
    host.setAttribute('role', 'group');
    host.setAttribute('aria-label', label({ zh: '浅色与深色主题切换', en: 'Theme switcher' }));

    var items = [
      { mode: 'light', zh: '浅色', en: 'Light' },
      { mode: 'dark', zh: '深色', en: 'Dark' },
      { mode: 'system', zh: '跟随系统', en: 'Auto' }
    ];

    host.innerHTML = '';
    for (var i = 0; i < items.length; i++) {
      (function (it) {
        var btn = global.document.createElement('button');
        btn.type = 'button';
        btn.className = 'v54-ui-seg-btn';
        btn.setAttribute('data-v54-theme-set', it.mode);
        btn.setAttribute('aria-pressed', 'false');
        btn.textContent = label(it);
        btn.addEventListener('click', function () {
          set(it.mode);
        });
        host.appendChild(btn);
      })(items[i]);
    }
    syncControls();
  }

  function apply(m) {
    mode = VALID[m] ? m : 'system';
    var theme = resolve(mode);
    var root = global.document.documentElement;
    root.setAttribute('data-theme', theme);
    root.setAttribute('data-v54-theme-mode', mode);
    root.style.colorScheme = theme;
    syncControls();
    for (var i = 0; i < listeners.length; i++) {
      try {
        listeners[i]({ theme: theme, mode: mode });
      } catch (e) { /* 单个订阅者异常不影响全局 */ }
    }
    try {
      global.dispatchEvent(new CustomEvent('via54:themechange', {
        detail: { theme: theme, mode: mode }
      }));
    } catch (e) { /* 忽略 */ }
    return theme;
  }

  function set(m) {
    writeMode(m);
    return apply(m);
  }

  function toggle() {
    return set(resolve(mode) === 'dark' ? 'light' : 'dark');
  }

  function init() {
    apply(readMode());

    var hosts = global.document.querySelectorAll('[data-v54-theme-host]');
    for (var i = 0; i < hosts.length; i++) buildControls(hosts[i]);

    // 兼容旧标记：页面内散落的 [data-theme-set] 按钮
    var legacy = global.document.querySelectorAll('[data-theme-set]');
    for (var j = 0; j < legacy.length; j++) {
      (function (btn) {
        if (btn.getAttribute('data-v54-legacy-bound') === '1') return;
        btn.setAttribute('data-v54-legacy-bound', '1');
        btn.addEventListener('click', function () {
          set(btn.getAttribute('data-theme-set'));
        });
      })(legacy[j]);
    }

    // 语言切换后刷新控件文案（theme / i18n 松耦合，仅依赖事件）
    global.addEventListener('via54:langchange', function () {
      var hs = global.document.querySelectorAll('[data-v54-theme-host]');
      for (var y = 0; y < hs.length; y++) {
        hs[y].setAttribute('data-v54-ready', '0');
        buildControls(hs[y]);
      }
    });

    if (mql) {
      var onSys = function () {
        if (mode === 'system') apply('system');
      };
      if (mql.addEventListener) mql.addEventListener('change', onSys);
      else if (mql.addListener) mql.addListener(onSys);
    }

    // SPA / 动态节点：后续插入的宿主自动接管
    if (global.MutationObserver) {
      var mo = new MutationObserver(function (records) {
        for (var k = 0; k < records.length; k++) {
          var added = records[k].addedNodes;
          for (var n = 0; n < added.length; n++) {
            var node = added[n];
            if (node.nodeType !== 1) continue;
            if (node.hasAttribute && node.hasAttribute('data-v54-theme-host')) buildControls(node);
            var inner = node.querySelectorAll ? node.querySelectorAll('[data-v54-theme-host]') : [];
            for (var x = 0; x < inner.length; x++) buildControls(inner[x]);
          }
        }
      });
      mo.observe(global.document.documentElement, { childList: true, subtree: true });
    }
  }

  global.Via54Theme = {
    version: '1.0.0',
    get: function () { return mode; },
    getTheme: function () { return resolve(mode); },
    set: set,
    toggle: toggle,
    apply: apply,
    resolve: resolve,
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
