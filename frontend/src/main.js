/* ============================================================
   签名证书管理器 — 前端逻辑（原生 JS，无构建步骤）
   与 Go 后端通过 Wails 注入的 window.go.main.App 通信
   ============================================================ */
(function () {
  'use strict';

  /* ---------------------------------------------------------- 图标 */

  const I = {
    shield:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l7 3v5c0 4.4-2.9 8.2-7 9.5C7.9 19.2 5 15.4 5 11V6l7-3z"/><path d="M9.2 12l2 2 3.6-3.8"/></svg>',
    shieldOff:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l7 3v5c0 4.4-2.9 8.2-7 9.5C7.9 19.2 5 15.4 5 11V6l7-3z"/><path d="M9.5 12h5"/></svg>',
    plus: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>',
    copy:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11" height="11" rx="2.5"/><path d="M5 15V6.5A2.5 2.5 0 017.5 4H15"/></svg>',
    folder:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 7.5A2.5 2.5 0 016 5h3.6l2 2.2H18a2.5 2.5 0 012.5 2.5v7.8A2.5 2.5 0 0118 20H6a2.5 2.5 0 01-2.5-2.5v-10z"/></svg>',
    folderOpen:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8V6.5A2 2 0 015.5 4.5h3.2l1.8 2H17a2 2 0 012 2v1"/><path d="M4.2 10.5h16.2l-1.5 7.4A2 2 0 0117 19.5H6.4a2 2 0 01-2-1.6l-1.2-7.4z"/></svg>',
    chevron:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 5l7 7-7 7"/></svg>',
    x: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>',
    eye:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="3"/></svg>',
    eyeOff:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 3l18 18"/><path d="M10.6 6.1A10.7 10.7 0 0112 6c6 0 9.5 6 9.5 6a17 17 0 01-3.2 3.8M6.6 6.9C4 8.6 2.5 12 2.5 12S6 18 12 18c1.4 0 2.6-.3 3.8-.8"/><path d="M9.9 9.9a3 3 0 004.2 4.2"/></svg>',
    refresh:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M20 11a8 8 0 00-14.3-4.2L4 8.5"/><path d="M4 4.5v4h4"/><path d="M4 13a8 8 0 0014.3 4.2L20 15.5"/><path d="M20 19.5v-4h-4"/></svg>',
    trash:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7h16"/><path d="M9.5 7V4.8h5V7"/><path d="M6.2 7l.9 12.2A1.8 1.8 0 008.9 21h6.2a1.8 1.8 0 001.8-1.8L17.8 7"/><path d="M10 11v6M14 11v6"/></svg>',
    checkCircle:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8.5"/><path d="M8.5 12.2l2.4 2.4 4.6-5"/></svg>',
    check: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.5l4.2 4.2L19 7"/></svg>',
    alertTriangle:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4l9 15.5H3L12 4z"/><path d="M12 10v4.2"/><circle cx="12" cy="16.7" r="0.6" fill="currentColor"/></svg>',
    alertCircle:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8.5"/><path d="M12 7.8v5"/><circle cx="12" cy="16" r="0.6" fill="currentColor"/></svg>',
    alertOctagon:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M8.2 3.5h7.6l4.7 4.7v7.6l-4.7 4.7H8.2l-4.7-4.7V8.2l4.7-4.7z"/><path d="M12 8v4.5"/><circle cx="12" cy="15.7" r="0.6" fill="currentColor"/></svg>',
    info:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8.5"/><path d="M12 11v5"/><circle cx="12" cy="8" r="0.6" fill="currentColor"/></svg>',
    key:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="15" r="4"/><path d="M11 12l8.5-8.5"/><path d="M16 7l2.8 2.8"/><path d="M13.5 9.5l2.2 2.2"/></svg>',
    fileText:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 3.5h7l4 4V19a1.5 1.5 0 01-1.5 1.5h-9A1.5 1.5 0 016 19V5A1.5 1.5 0 017.5 3.5z"/><path d="M14 3.5V8h4"/><path d="M9 12.5h6M9 16h6"/></svg>',
    sparkles:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4l1.7 4.6L17.3 10.3l-4.6 1.7L11 16.6l-1.7-4.6L4.7 10.3l4.6-1.7L11 4z"/><path d="M18.5 14.5l.8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8.8-2z"/></svg>',
    clock:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 1.8"/></svg>',
    layers:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4l8 4-8 4-8-4 8-4z"/><path d="M4 12l8 4 8-4"/><path d="M4 16l8 4 8-4"/></svg>',
    download:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11"/><path d="M8 11l4 4 4-4"/><path d="M5 19h14"/></svg>',
    shieldKey:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l7 3v5c0 4.4-2.9 8.2-7 9.5C7.9 19.2 5 15.4 5 11V6l7-3z"/><circle cx="12" cy="10.6" r="1.9"/><path d="M12 12.5v3.4"/></svg>',
  };

  const STATUS = {
    valid: { label: '有效', cls: 'valid' },
    expiring: { label: '即将过期', cls: 'expiring' },
    expired: { label: '已过期', cls: 'expired' },
    missing: { label: '文件缺失', cls: 'missing' },
  };

  const STAT_DEFS = [
    { key: 'total', label: '证书总数', tone: 'tone-total', icon: 'layers', filter: 'all' },
    { key: 'valid', label: '有效', tone: 'tone-valid', icon: 'checkCircle', filter: 'valid' },
    { key: 'expiring', label: '即将过期', tone: 'tone-expiring', icon: 'clock', filter: 'expiring' },
    { key: 'expired', label: '已过期', tone: 'tone-expired', icon: 'alertOctagon', filter: 'expired' },
    { key: 'missing', label: '文件缺失', tone: 'tone-missing', icon: 'shieldOff', filter: 'missing' },
  ];

  /* ---------------------------------------------------------- 状态与元素 */

  const state = {
    overview: null,
    filter: 'all',
    search: '',
    drawerId: null,
    reveal: {},
    modalOpen: false,
  };

  const $ = (sel, root) => (root || document).querySelector(sel);
  const $$ = (sel, root) => Array.prototype.slice.call((root || document).querySelectorAll(sel));

  const els = {};

  function cacheEls() {
    els.nav = $('#nav');
    els.stats = $('#stats');
    els.list = $('#list');
    els.search = $('#searchInput');
    els.searchClear = $('#searchClear');
    els.dataChip = $('#dataChip');
    els.dataChipText = $('#dataChipText');
    els.sidebarDataDir = $('#sidebarDataDir');
    els.keytoolPill = $('#keytoolPill');
    els.keytoolText = $('#keytoolText');
    els.backdrop = $('#backdrop');
    els.drawer = $('#drawer');
    els.modal = $('#modal');
    els.toasts = $('#toasts');
    els.btnNew = $('#btnNew');
    els.btnImport = $('#btnImport');
    els.btnSettings = $('#btnSettings');
    els.btnOpenData = $('#btnOpenData');
  }

  /* ---------------------------------------------------------- 基础工具 */

  function esc(v) {
    return String(v === null || v === undefined ? '' : v).replace(/[&<>"']/g, function (ch) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch];
    });
  }

  function errMsg(e) {
    if (!e) return '未知错误';
    if (typeof e === 'string') return e;
    if (e.message) return e.message;
    try {
      return JSON.stringify(e);
    } catch (_) {
      return String(e);
    }
  }

  async function api(method) {
    const args = Array.prototype.slice.call(arguments, 1);
    const fn = window.go && window.go.main && window.go.main.App && window.go.main.App[method];
    if (typeof fn !== 'function') {
      throw new Error('后端接口不可用：' + method);
    }
    return await fn.apply(null, args);
  }

  function toast(msg, type) {
    const el = document.createElement('div');
    el.className = 'toast' + (type === 'error' ? ' error' : '');
    el.innerHTML = (type === 'error' ? I.alertCircle : I.checkCircle) + '<span>' + esc(msg) + '</span>';
    els.toasts.appendChild(el);
    setTimeout(
      function () {
        el.classList.add('out');
        setTimeout(function () {
          el.remove();
        }, 230);
      },
      type === 'error' ? 5200 : 3000
    );
    while (els.toasts.children.length > 4) {
      els.toasts.firstElementChild.remove();
    }
  }

  async function copyText(text, okMsg) {
    try {
      await api('CopyText', text);
      toast(okMsg || '已复制到剪贴板');
      return;
    } catch (_) {
      /* 回退到浏览器剪贴板 */
    }
    try {
      await navigator.clipboard.writeText(text);
      toast(okMsg || '已复制到剪贴板');
    } catch (e) {
      toast('复制失败：' + errMsg(e), 'error');
    }
  }

  function fmtDate(iso) {
    if (!iso) return '—';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return iso;
    const p = function (n) {
      return String(n).padStart(2, '0');
    };
    return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate());
  }

  function fmtDateTime(iso) {
    if (!iso) return '—';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return iso;
    const p = function (n) {
      return String(n).padStart(2, '0');
    };
    return fmtDate(iso) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes());
  }

  function statusMeta(c) {
    return STATUS[c.status] || STATUS.missing;
  }

  function shortFp(fp) {
    if (!fp) return '—';
    if (fp.length <= 34) return fp;
    return fp.slice(0, 21) + '…' + fp.slice(-11);
  }

  function expiryText(c) {
    const st = statusMeta(c);
    if (st.cls === 'missing') return 'jks 文件不存在';
    if (st.cls === 'expired') return '已过期 ' + Math.abs(c.daysLeft).toLocaleString('zh-CN') + ' 天';
    return '剩余 ' + Number(c.daysLeft || 0).toLocaleString('zh-CN') + ' 天';
  }

  function findCert(id) {
    if (!state.overview) return null;
    return state.overview.certificates.find(function (c) {
      return c.id === id;
    });
  }

  /* ---------------------------------------------------------- 渲染：侧边栏 / 统计 / 列表 */

  function render() {
    const ov = state.overview || { certificates: [], stats: {}, dataDir: '' };
    renderNav(ov);
    renderStats(ov);
    renderSidebar(ov);
    renderList(ov);
    syncDrawer();
  }

  function renderNav(ov) {
    $$('.nav-item', els.nav).forEach(function (btn) {
      btn.classList.toggle('active', btn.dataset.filter === state.filter);
    });
    $$('[data-count]', els.nav).forEach(function (el) {
      const k = el.dataset.count;
      el.textContent = String(k === 'all' ? ov.stats.total || 0 : ov.stats[k] || 0);
    });
  }

  function renderStats(ov) {
    const s = ov.stats || {};
    const subs = {
      total: '已登记的证书',
      valid: '剩余 > ' + (ov.expiringDays || 90) + ' 天',
      expiring: '≤ ' + (ov.expiringDays || 90) + ' 天内到期',
      expired: '需要尽快轮换',
      missing: 'jks 文件不存在',
    };
    els.stats.innerHTML = STAT_DEFS.map(function (d) {
      const active = state.filter === d.filter ? ' active' : '';
      return (
        '<button type="button" class="stat-card ' + d.tone + active + '" data-filter="' + d.filter + '">' +
        '<div class="stat-top"><span class="stat-label">' + d.label + '</span><span class="stat-ico">' + I[d.icon] + '</span></div>' +
        '<div class="stat-value">' + (s[d.key] || 0) + '</div>' +
        '<div class="stat-sub">' + subs[d.key] + '</div>' +
        '</button>'
      );
    }).join('');
  }

  function renderSidebar(ov) {
    els.sidebarDataDir.textContent = ov.dataDir || '—';
    els.dataChipText.textContent = ov.dataDir || 'data';
    els.dataChip.title = '点击打开数据目录：' + (ov.dataDir || '');
    if (ov.keytoolPath && !ov.keytoolError) {
      els.keytoolPill.classList.remove('bad');
      els.keytoolText.textContent = 'keytool 已就绪 · ' + shortJdkVersion(ov.keytoolVersion || '');
      els.keytoolPill.title = ov.keytoolPath + (ov.keytoolVersion ? '\n' + ov.keytoolVersion : '');
    } else {
      els.keytoolPill.classList.add('bad');
      els.keytoolText.textContent = ov.keytoolError || '未检测到 keytool';
      els.keytoolPill.title = ov.keytoolError || '';
    }
  }

  function shortJdkVersion(v) {
    const m = /version\s+"?([^"\s]+)"?/i.exec(v || '');
    return m ? m[1] : (v || '').slice(0, 26);
  }

  function filteredCerts(ov) {
    const q = state.search.trim().toLowerCase();
    return (ov.certificates || []).filter(function (c) {
      if (state.filter !== 'all' && c.status !== state.filter) return false;
      if (!q) return true;
      return [c.name, c.projectKey, c.alias, c.fileStem, c.sha256, c.sha1, c.subject, c.issuer].some(function (v) {
        return (v || '').toLowerCase().indexOf(q) >= 0;
      });
    });
  }

  function certCard(c) {
    const st = statusMeta(c);
    const keyText = c.keyDesc || (c.keySize ? c.keySize + '-bit ' + c.keyAlg : c.keyAlg || '—');
    const expCls = st.cls === 'expiring' || st.cls === 'expired' ? ' is-' + st.cls : '';
    return (
      '<div class="cert-card" role="button" tabindex="0" data-id="' + c.id + '" aria-label="查看证书 ' + esc(c.name) + ' 详情">' +
      '<div class="cert-icon st-' + st.cls + '">' + I.shieldKey + '</div>' +
      '<div class="cert-main">' +
      '<div class="cert-title-row"><span class="cert-name">' + esc(c.name) + '</span><span class="badge badge-' + st.cls + '">' + st.label + '</span></div>' +
      '<div class="cert-meta">' +
      '<span class="tag" title="数据目录">' + esc(c.projectKey) + '</span>' +
      '<span>别名 <b class="mono">' + esc(c.alias) + '</b></span>' +
      '<span>' + esc(keyText) + '</span>' +
      '</div></div>' +
      '<div class="cert-expiry' + expCls + '">' +
      '<div class="cell-label">有效期至</div>' +
      '<div class="cell-value">' + fmtDate(c.notAfter) + '</div>' +
      '<div class="cell-sub">' + expiryText(c) + '</div>' +
      '</div>' +
      '<div class="cert-fp">' +
      '<div class="cell-label">SHA-256 指纹</div>' +
      '<div class="fp mono" title="' + esc(c.sha256) + '">' + esc(shortFp(c.sha256)) + '</div>' +
      '</div>' +
      '<div class="cert-actions">' +
      '<button class="icon-btn" title="复制 keystore.properties 内容" data-act="copy-props">' + I.copy + '</button>' +
      '<button class="icon-btn" title="打开所在目录" data-act="open-dir">' + I.folder + '</button>' +
      '<button class="icon-btn" title="查看详情" data-act="detail">' + I.chevron + '</button>' +
      '</div>' +
      '</div>'
    );
  }

  function renderList(ov) {
    const all = ov.certificates || [];
    const certs = filteredCerts(ov);
    let html = '';

    if (ov.keytoolError) {
      html +=
        '<div class="banner banner-error" style="margin-bottom:2px">' + I.alertTriangle +
        '<span><b>keytool 不可用：</b>' + esc(ov.keytoolError) + '。可以在左下角「设置」中指定 keytool 路径（JDK 的 bin 目录）。</span></div>';
    }

    if (all.length === 0) {
      html +=
        '<div class="empty">' +
        '<div class="empty-ico">' + I.shieldKey + '</div>' +
        '<div class="empty-title">还没有签名证书</div>' +
        '<div class="empty-desc">点击「新建证书」用 JDK keytool 生成第一个 Android 签名证书，并在 data 目录下输出 jks 与 keystore.properties；也可以导入已有的密钥库文件。</div>' +
        '<button class="btn btn-primary" id="btnEmptyAction">' + I.plus + '<span>新建证书</span></button>' +
        '</div>';
    } else if (certs.length === 0) {
      html +=
        '<div class="empty">' +
        '<div class="empty-ico">' + I.shield + '</div>' +
        '<div class="empty-title">没有符合条件的证书</div>' +
        '<div class="empty-desc">当前筛选或搜索条件下没有匹配的证书，试试切换筛选条件或清空搜索关键词。</div>' +
        '<button class="btn btn-ghost" id="btnEmptyAction">重置筛选</button>' +
        '</div>';
    } else {
      html += certs.map(certCard).join('');
    }

    els.list.innerHTML = html;
    const emptyBtn = $('#btnEmptyAction', els.list);
    if (emptyBtn) {
      emptyBtn.addEventListener('click', function () {
        if (all.length === 0) {
          openGenerateModal();
        } else {
          state.filter = 'all';
          state.search = '';
          els.search.value = '';
          els.searchClear.classList.add('hidden');
          render();
        }
      });
    }
  }

  /* ---------------------------------------------------------- 详情抽屉 */

  function openDrawer(id) {
    const c = findCert(id);
    if (!c) return;
    state.drawerId = id;
    renderDrawer(c, true);
    els.drawer.classList.add('open');
    els.drawer.setAttribute('aria-hidden', 'false');
    els.backdrop.classList.remove('hidden');
  }

  function closeDrawer() {
    state.drawerId = null;
    els.drawer.classList.remove('open');
    els.drawer.setAttribute('aria-hidden', 'true');
    els.backdrop.classList.add('hidden');
  }

  function renderDrawer(c, resetScroll) {
    const body = els.drawer.querySelector('.drawer-body');
    const prev = body ? body.scrollTop : 0;
    els.drawer.innerHTML = buildDrawer(c);
    const next = els.drawer.querySelector('.drawer-body');
    if (next) next.scrollTop = resetScroll ? 0 : prev;
  }

  function syncDrawer() {
    if (state.drawerId === null) return;
    const c = findCert(state.drawerId);
    if (!c) {
      closeDrawer();
      return;
    }
    renderDrawer(c, false);
  }

  function buildDrawer(c) {
    const st = statusMeta(c);
    const banners = [];
    if (st.cls === 'expiring') {
      banners.push(
        '<div class="banner banner-warn">' + I.clock + '<span>该证书将在 <b>' + Number(c.daysLeft).toLocaleString('zh-CN') + '</b> 天后到期（' + fmtDate(c.notAfter) + '）。请提前规划证书轮换，避免影响后续版本发布。</span></div>'
      );
    }
    if (st.cls === 'expired') {
      banners.push(
        '<div class="banner banner-error">' + I.alertTriangle + '<span>该证书已于 <b>' + fmtDate(c.notAfter) + '</b> 过期（已过期 ' + Math.abs(c.daysLeft).toLocaleString('zh-CN') + ' 天），无法继续用于新版本签名。</span></div>'
      );
    }
    if (st.cls === 'missing') {
      banners.push(
        '<div class="banner banner-error">' + I.alertTriangle + '<span>找不到证书文件 <b class="mono">data/' + esc(c.storeFile) + '</b>，文件可能被移动或删除，目前仅剩登记记录。</span></div>'
      );
    }
    if (c.fileExists && !c.propsExists) {
      banners.push(
        '<div class="banner banner-warn">' + I.alertCircle + '<span>缺少 <b class="mono">keystore.properties</b>，可点击下方「重写 properties」重新生成。</span></div>'
      );
    }

    const field = function (label, value, opts) {
      opts = opts || {};
      return (
        '<div class="field' + (opts.full ? ' full' : '') + '">' +
        '<div class="field-label">' + label + '</div>' +
        '<div class="field-value' + (opts.mono ? ' mono' : '') + (value ? '' : ' empty-val') + '">' + (value ? esc(value) : '—') + '</div>' +
        '</div>'
      );
    };

    const pwdRow = function (kind, label, keyName, value) {
      const shown = !!state.reveal[c.id + ':' + kind];
      return (
        '<div class="pwd-row">' +
        '<div class="pwd-label"><b>' + label + '</b><span>' + keyName + '</span></div>' +
        '<div class="pwd-value">' + (shown ? esc(value) : '••••••••••••') + '</div>' +
        '<button class="icon-btn sm" data-action="toggle-pwd" data-kind="' + kind + '" title="' + (shown ? '隐藏密码' : '显示密码') + '">' + (shown ? I.eyeOff : I.eye) + '</button>' +
        '<button class="icon-btn sm" data-action="copy-pwd" data-kind="' + kind + '" title="复制密码">' + I.copy + '</button>' +
        '</div>'
      );
    };

    const keyText = c.keyDesc || (c.keySize ? c.keySize + '-bit ' + c.keyAlg : c.keyAlg || '');

    return (
      '<div class="drawer-head">' +
      '<div class="drawer-head-left">' +
      '<div class="drawer-eyebrow">证书详情</div>' +
      '<h2>' + esc(c.name) + '</h2>' +
      '<div class="drawer-sub mono">data/' + esc(c.propsFile) + '</div>' +
      '</div>' +
      '<div class="drawer-head-right">' +
      '<span class="badge badge-' + st.cls + '">' + st.label + '</span>' +
      '<button class="icon-btn" data-action="close" title="关闭">' + I.x + '</button>' +
      '</div>' +
      '</div>' +
      '<div class="drawer-body">' +
      banners.join('') +
      '<div class="d-section">' +
      '<div class="d-section-title">签名文件</div>' +
      '<div class="file-row">' +
      '<div class="file-ico">' + I.key + '</div>' +
      '<div class="file-info"><div class="file-label">JKS 密钥库文件' + (c.fileExists ? '' : ' · 文件缺失') + '</div>' +
      '<div class="file-path' + (c.fileExists ? '' : ' missing') + '">data/' + esc(c.storeFile) + '</div></div>' +
      '<button class="mini-btn" data-action="copy-path" data-path="data/' + esc(c.storeFile) + '">复制路径</button>' +
      '</div>' +
      '<div class="file-row">' +
      '<div class="file-ico">' + I.fileText + '</div>' +
      '<div class="file-info"><div class="file-label">Android 配置文件' + (c.propsExists ? '' : ' · 文件缺失') + '</div>' +
      '<div class="file-path' + (c.propsExists ? '' : ' missing') + '">data/' + esc(c.propsFile) + '</div></div>' +
      '<button class="mini-btn" data-action="copy-path" data-path="data/' + esc(c.propsFile) + '">复制路径</button>' +
      '</div>' +
      '<div class="code-block">' +
      '<div class="code-head"><span>keystore.properties</span><div class="code-btns">' +
      '<button class="code-btn" data-action="rewrite" title="按当前记录重新生成该文件">重写</button>' +
      '<button class="code-btn" data-action="copy-props">复制</button>' +
      '</div></div>' +
      '<pre>' + esc(c.propertiesContent) + '</pre>' +
      '</div>' +
      '</div>' +
      '<div class="d-section">' +
      '<div class="d-section-title">证书信息</div>' +
      '<div class="field-grid">' +
      field('别名 alias', c.alias, { mono: true }) +
      field('密钥库类型', c.storeType, { mono: true }) +
      field('密钥算法', keyText) +
      field('签名算法', c.sigAlg, { mono: true }) +
      field('生效时间', fmtDateTime(c.notBefore)) +
      field('到期时间', fmtDateTime(c.notAfter)) +
      field('证书版本', c.certVersion ? 'V' + c.certVersion : '') +
      field('序列号', c.serial, { mono: true }) +
      field('主题 Subject', c.subject, { mono: true, full: true }) +
      field('颁发者 Issuer', c.issuer, { mono: true, full: true }) +
      field('SHA-256 指纹', c.sha256, { mono: true, full: true }) +
      field('SHA-1 指纹', c.sha1, { mono: true, full: true }) +
      '</div>' +
      '</div>' +
      '<div class="d-section">' +
      '<div class="d-section-title">密码凭据</div>' +
      pwdRow('store', '存储密码', 'storePassword', c.storePassword) +
      pwdRow('key', '密钥密码', 'keyPassword', c.keyPassword) +
      '</div>' +
      '</div>' +
      '<div class="drawer-foot">' +
      '<button class="btn btn-ghost btn-sm" data-action="refresh">' + I.refresh + '<span>重新校验</span></button>' +
      '<button class="btn btn-ghost btn-sm" data-action="open-dir">' + I.folder + '<span>打开所在目录</span></button>' +
      '<div class="spacer"></div>' +
      '<button class="btn btn-outline-danger btn-sm" data-action="delete">' + I.trash + '<span>删除证书</span></button>' +
      '</div>'
    );
  }

  /* ---------------------------------------------------------- 弹窗基础设施 */

  function openModal(html) {
    els.modal.innerHTML = '<div class="modal">' + html + '</div>';
    els.modal.classList.remove('hidden');
    state.modalOpen = true;
  }

  function closeModal() {
    els.modal.classList.add('hidden');
    els.modal.innerHTML = '';
    state.modalOpen = false;
  }

  function toggleEye(inputId, btn) {
    const input = document.getElementById(inputId);
    if (!input) return;
    const show = input.type === 'password';
    input.type = show ? 'text' : 'password';
    if (btn) btn.innerHTML = show ? I.eyeOff : I.eye;
  }

  /* ---------------------------------------------------------- 随机密码 */

  const PW_LOWER = 'abcdefghijkmnopqrstuvwxyz';
  const PW_UPPER = 'ABCDEFGHJKLMNPQRSTUVWXYZ';
  const PW_DIGIT = '23456789';
  const PW_SYMBOL = '@%^&*-_+';

  function randInt(n) {
    const buf = new Uint32Array(1);
    window.crypto.getRandomValues(buf);
    return buf[0] % n;
  }

  function pick(chars) {
    return chars[randInt(chars.length)];
  }

  function genPassword() {
    const all = PW_LOWER + PW_UPPER + PW_DIGIT + PW_SYMBOL;
    const chars = [pick(PW_LOWER), pick(PW_UPPER), pick(PW_DIGIT), pick(PW_SYMBOL)];
    while (chars.length < 20) chars.push(pick(all));
    for (let i = chars.length - 1; i > 0; i--) {
      const j = randInt(i + 1);
      const t = chars[i];
      chars[i] = chars[j];
      chars[j] = t;
    }
    const groups = [];
    for (let i = 0; i < chars.length; i += 4) groups.push(chars.slice(i, i + 4).join(''));
    return groups.join('-');
  }

  /* ---------------------------------------------------------- 新建证书弹窗 */

  function openGenerateModal() {
    const html =
      '<div class="modal-head">' +
      '<div><h3 class="modal-title">新建签名证书</h3>' +
      '<p class="modal-desc">调用 JDK keytool 生成自签名证书，并在 data 目录下写出 jks 与 keystore.properties。</p></div>' +
      '<button class="icon-btn" data-modal-close title="关闭">' + I.x + '</button>' +
      '</div>' +
      '<form id="genForm" novalidate>' +
      '<div class="modal-body">' +
      '<div class="form-error hidden" id="genError">' + I.alertCircle + '<span></span></div>' +
      '<div class="form-section">' +
      '<div class="form-title">基本信息</div>' +
      '<div class="form-grid">' +
      '<div class="form-field"><label for="g-name">证书名称 <span class="req">*</span></label>' +
      '<input class="input" id="g-name" type="text" maxlength="40" placeholder="例如：只为你记账" autocomplete="off" /></div>' +
      '<div class="form-field"><label for="g-projectKey">数据目录 <span class="req">*</span></label>' +
      '<input class="input mono" id="g-projectKey" type="text" maxlength="40" placeholder="例如：youraccountbook" autocomplete="off" spellcheck="false" />' +
      '<div class="hint">在 data/ 下创建的目录名，仅限字母、数字、点、下划线、连字符。</div></div>' +
      '<div class="form-field"><label for="g-fileStem">JKS 文件名 <span class="req">*</span></label>' +
      '<input class="input mono" id="g-fileStem" type="text" maxlength="60" placeholder="例如：accountbook-release" autocomplete="off" spellcheck="false" />' +
      '<div class="hint">无需填写 .jks 后缀，系统会自动补全。</div></div>' +
      '<div class="form-field"><label for="g-alias">密钥别名 alias <span class="req">*</span></label>' +
      '<input class="input mono" id="g-alias" type="text" maxlength="40" placeholder="例如：accountbook" autocomplete="off" spellcheck="false" /></div>' +
      '<div class="form-field full"><div class="preview-box">' +
      '<div class="preview-title">' + I.folder + '<span>将生成的文件</span></div>' +
      '<div class="preview-line" id="g-preview-jks"></div>' +
      '<div class="preview-line" id="g-preview-props"></div>' +
      '</div></div>' +
      '</div></div>' +

      '<div class="form-section">' +
      '<div class="form-title">密码</div>' +
      '<div class="form-grid">' +
      '<div class="form-field"><label for="g-storePass">存储密码 storePassword <span class="req">*</span></label>' +
      '<div class="pw-wrap"><input class="input mono" id="g-storePass" type="password" maxlength="64" placeholder="至少 6 位" autocomplete="new-password" />' +
      '<div class="pw-tools"><button type="button" class="icon-btn sm" data-eye="g-storePass" title="显示 / 隐藏">' + I.eye + '</button>' +
      '<button type="button" class="icon-btn sm" id="btnGenPass" title="生成随机强密码">' + I.sparkles + '</button></div></div></div>' +
      '<div class="form-field"><label for="g-keyPass">密钥密码 keyPassword <span class="req">*</span></label>' +
      '<div class="pw-wrap"><input class="input mono" id="g-keyPass" type="password" maxlength="64" placeholder="至少 6 位" autocomplete="new-password" />' +
      '<div class="pw-tools"><button type="button" class="icon-btn sm" data-eye="g-keyPass" title="显示 / 隐藏">' + I.eye + '</button></div></div>' +
      '<label class="checkbox" style="margin-top:7px"><input type="checkbox" id="g-samePass" checked /><span>与存储密码相同（PKCS12 必须一致）</span></label></div>' +
      '</div></div>' +

      '<div class="form-section">' +
      '<div class="form-title">密钥参数</div>' +
      '<div class="form-grid">' +
      '<div class="form-field"><label for="g-keyAlg">密钥算法</label>' +
      '<select class="select" id="g-keyAlg"><option value="RSA">RSA（Android 常用）</option><option value="EC">EC（椭圆曲线）</option></select></div>' +
      '<div class="form-field"><label for="g-keySize">密钥长度</label><select class="select" id="g-keySize"></select></div>' +
      '<div class="form-field"><label for="g-validity">有效期（天） <span class="req">*</span></label>' +
      '<input class="input mono" id="g-validity" type="number" min="1" max="36500" value="10000" />' +
      '<div class="chips" id="validityChips">' +
      '<button type="button" class="chip-btn" data-days="3650">10 年</button>' +
      '<button type="button" class="chip-btn active" data-days="10000">10000 天</button>' +
      '<button type="button" class="chip-btn" data-days="10950">30 年</button>' +
      '<button type="button" class="chip-btn" data-days="18250">50 年</button>' +
      '</div></div>' +
      '<div class="form-field"><label for="g-storeType">密钥库类型</label>' +
      '<select class="select" id="g-storeType"><option value="PKCS12">PKCS12（推荐，JDK 默认）</option><option value="JKS">JKS（旧格式）</option></select>' +
      '<div class="hint">文件统一以 .jks 命名；PKCS12 要求两个密码一致。</div></div>' +
      '</div></div>' +

      '<div class="form-section">' +
      '<div class="form-title">证书主题（Distinguished Name）</div>' +
      '<div class="form-grid">' +
      '<div class="form-field"><label for="g-cn">CN 通用名称 <span class="req">*</span></label>' +
      '<input class="input" id="g-cn" type="text" maxlength="64" placeholder="通常为应用名或开发者名称" autocomplete="off" /></div>' +
      '<div class="form-field"><label for="g-ou">OU 组织单位</label>' +
      '<input class="input" id="g-ou" type="text" maxlength="64" placeholder="选填" autocomplete="off" /></div>' +
      '<div class="form-field"><label for="g-o">O 组织名称</label>' +
      '<input class="input" id="g-o" type="text" maxlength="64" placeholder="选填" autocomplete="off" /></div>' +
      '<div class="form-field"><label for="g-l">L 城市 / 地区</label>' +
      '<input class="input" id="g-l" type="text" maxlength="64" placeholder="选填" autocomplete="off" /></div>' +
      '<div class="form-field"><label for="g-st">ST 省份 / 州</label>' +
      '<input class="input" id="g-st" type="text" maxlength="64" placeholder="选填" autocomplete="off" /></div>' +
      '<div class="form-field"><label for="g-c">C 国家代码</label>' +
      '<input class="input mono" id="g-c" type="text" maxlength="2" value="CN" placeholder="如 CN" autocomplete="off" spellcheck="false" /></div>' +
      '</div></div>' +
      '</div>' +
      '<div class="modal-foot">' +
      '<button type="button" class="btn btn-ghost" data-modal-close>取消</button>' +
      '<button type="submit" class="btn btn-primary" id="btnGenSubmit">' + I.key + '<span>生成证书</span></button>' +
      '</div>' +
      '</form>';

    openModal(html);

    const root = els.modal;
    const el = function (id) {
      return document.getElementById(id);
    };
    const nameEl = el('g-name');
    const keyEl = el('g-projectKey');
    const stemEl = el('g-fileStem');
    const aliasEl = el('g-alias');
    const storePassEl = el('g-storePass');
    const keyPassEl = el('g-keyPass');
    const sameEl = el('g-samePass');
    const algEl = el('g-keyAlg');
    const sizeEl = el('g-keySize');
    const validityEl = el('g-validity');
    const cnEl = el('g-cn');
    const errBox = el('genError');

    const touched = { key: false, stem: false, alias: false, cn: false };

    function setKeySizeOptions(alg) {
      const opts = alg === 'EC'
        ? [['256', '256 位'], ['384', '384 位'], ['521', '521 位']]
        : [['2048', '2048 位（推荐）'], ['3072', '3072 位'], ['4096', '4096 位']];
      sizeEl.innerHTML = opts.map(function (o) {
        return '<option value="' + o[0] + '">' + o[1] + '</option>';
      }).join('');
    }
    setKeySizeOptions('RSA');

    function updatePreview() {
      const key = keyEl.value.trim();
      const stem = stemEl.value.trim().replace(/\.jks$/i, '');
      const keyPh = key ? 'ph' : 'ph todo';
      const stemPh = stem ? 'ph' : 'ph todo';
      el('g-preview-jks').innerHTML =
        'data/<span class="' + keyPh + '">' + esc(key || '数据目录') + '</span>/keystore/<span class="' + stemPh + '">' + esc(stem || '文件名') + '</span>.jks';
      el('g-preview-props').innerHTML =
        'data/<span class="' + keyPh + '">' + esc(key || '数据目录') + '</span>/keystore.properties';
    }
    updatePreview();

    nameEl.addEventListener('input', function () {
      if (!touched.cn) cnEl.value = nameEl.value.trim();
    });
    keyEl.addEventListener('input', function () {
      touched.key = true;
      const v = keyEl.value.trim();
      if (!touched.stem) stemEl.value = v ? v + '-release' : '';
      if (!touched.alias) aliasEl.value = v;
      updatePreview();
    });
    stemEl.addEventListener('input', function () {
      touched.stem = true;
      updatePreview();
    });
    aliasEl.addEventListener('input', function () {
      touched.alias = true;
    });
    cnEl.addEventListener('input', function () {
      touched.cn = true;
    });

    storePassEl.addEventListener('input', function () {
      if (sameEl.checked) keyPassEl.value = storePassEl.value;
    });
    sameEl.addEventListener('change', function () {
      keyPassEl.disabled = sameEl.checked;
      if (sameEl.checked) keyPassEl.value = storePassEl.value;
    });
    el('btnGenPass').addEventListener('click', function () {
      const p = genPassword();
      storePassEl.value = p;
      storePassEl.type = 'text';
      const eyeBtn = root.querySelector('[data-eye="g-storePass"]');
      if (eyeBtn) eyeBtn.innerHTML = I.eyeOff;
      if (sameEl.checked) keyPassEl.value = p;
    });

    algEl.addEventListener('change', function () {
      setKeySizeOptions(algEl.value);
    });

    $$('#validityChips .chip-btn', root).forEach(function (btn) {
      btn.addEventListener('click', function () {
        validityEl.value = btn.dataset.days;
        $$('#validityChips .chip-btn', root).forEach(function (b) {
          b.classList.toggle('active', b === btn);
        });
      });
    });
    validityEl.addEventListener('input', function () {
      $$('#validityChips .chip-btn', root).forEach(function (b) {
        b.classList.toggle('active', b.dataset.days === validityEl.value);
      });
    });

    function showError(msg) {
      errBox.querySelector('span').textContent = msg;
      errBox.classList.remove('hidden');
      errBox.scrollIntoView({ block: 'nearest' });
    }

    const form = el('genForm');
    form.addEventListener('submit', async function (e) {
      e.preventDefault();
      errBox.classList.add('hidden');

      const req = {
        name: nameEl.value.trim(),
        projectKey: keyEl.value.trim(),
        fileStem: stemEl.value.trim(),
        alias: aliasEl.value.trim(),
        storePassword: storePassEl.value,
        keyPassword: sameEl.checked ? storePassEl.value : keyPassEl.value,
        keyAlg: algEl.value,
        keySize: Number(sizeEl.value) || 0,
        validityDays: Number(validityEl.value) || 0,
        storeType: el('g-storeType').value,
        dnameCN: cnEl.value.trim(),
        dnameOU: el('g-ou').value.trim(),
        dnameO: el('g-o').value.trim(),
        dnameL: el('g-l').value.trim(),
        dnameST: el('g-st').value.trim(),
        dnameC: el('g-c').value.trim(),
      };

      if (!req.name) return showError('请填写证书名称');
      if (!req.projectKey) return showError('请填写数据目录名');
      if (!req.fileStem) return showError('请填写 JKS 文件名');
      if (!req.alias) return showError('请填写密钥别名 alias');
      if (!req.dnameCN) return showError('请填写证书主题的 CN（通用名称）');
      if (!req.storePassword) return showError('请填写存储密码');
      if (!req.keyPassword) return showError('请填写密钥密码');

      const btn = el('btnGenSubmit');
      const orig = btn.innerHTML;
      btn.disabled = true;
      btn.innerHTML = I.clock + '<span>正在生成…</span>';
      try {
        const cert = await api('GenerateCertificate', req);
        closeModal();
        toast('证书「' + cert.name + '」已生成');
        await refresh();
        openDrawer(cert.id);
      } catch (err) {
        showError(errMsg(err));
        btn.disabled = false;
        btn.innerHTML = orig;
      }
    });

    setTimeout(function () {
      nameEl.focus();
    }, 40);
  }

  /* ---------------------------------------------------------- 导入证书弹窗 */

  function baseName(p) {
    const s = String(p || '').trim();
    const parts = s.split(/[\\/]/);
    return parts[parts.length - 1] || '';
  }

  function deriveKeyFromFile(p) {
    let stem = baseName(p).replace(/\.[^.]+$/, '').toLowerCase();
    stem = stem.replace(/(?:[-_.](?:release|debug|sign|signing))+$/g, '');
    stem = stem.replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
    if (!stem) return '';
    if (!/^[a-z0-9]/.test(stem)) stem = 'app-' + stem;
    return stem.slice(0, 40);
  }

  function openImportModal() {
    const html =
      '<div class="modal-head">' +
      '<div><h3 class="modal-title">导入已有证书</h3>' +
      '<p class="modal-desc">把已有的 jks / keystore 文件纳入管理：复制到 data 目录、生成 keystore.properties 并登记密码与指纹。</p></div>' +
      '<button class="icon-btn" data-modal-close title="关闭">' + I.x + '</button>' +
      '</div>' +
      '<form id="impForm" novalidate>' +
      '<div class="modal-body">' +
      '<div class="form-error hidden" id="impError">' + I.alertCircle + '<span></span></div>' +
      '<div class="banner banner-info">' + I.info +
      '<span>原始密钥库文件不会被修改或移动。导入后文件位于 <b class="mono">data/&lt;数据目录&gt;/keystore/</b>，并生成对应的 <b class="mono">keystore.properties</b>。</span></div>' +
      '<div class="form-section">' +
      '<div class="form-title">来源文件</div>' +
      '<div class="form-grid">' +
      '<div class="form-field full"><label for="i-source">已有密钥库文件路径 <span class="req">*</span></label>' +
      '<div class="input-with-btn"><input class="input mono" id="i-source" type="text" placeholder="例如：D:/project/app/keystore/app-release.jks" autocomplete="off" spellcheck="false" />' +
      '<button type="button" class="btn btn-ghost btn-sm" id="btnPickSource">' + I.folderOpen + '<span>浏览…</span></button></div></div>' +
      '<div class="form-field"><label for="i-storePass">存储密码 storePassword <span class="req">*</span></label>' +
      '<div class="pw-wrap"><input class="input mono" id="i-storePass" type="password" maxlength="64" placeholder="该密钥库的存储密码" autocomplete="off" />' +
      '<div class="pw-tools"><button type="button" class="icon-btn sm" data-eye="i-storePass" title="显示 / 隐藏">' + I.eye + '</button></div></div></div>' +
      '<div class="form-field"><label for="i-keyPass">密钥密码 keyPassword</label>' +
      '<div class="pw-wrap"><input class="input mono" id="i-keyPass" type="password" maxlength="64" placeholder="留空则与存储密码相同" autocomplete="off" />' +
      '<div class="pw-tools"><button type="button" class="icon-btn sm" data-eye="i-keyPass" title="显示 / 隐藏">' + I.eye + '</button></div></div>' +
      '<div class="hint">PKCS12 密钥库的两个密码必须一致；JKS 可不同。</div></div>' +
      '</div></div>' +
      '<div class="form-section">' +
      '<div class="form-title">登记信息</div>' +
      '<div class="form-grid">' +
      '<div class="form-field"><label for="i-name">证书名称</label>' +
      '<input class="input" id="i-name" type="text" maxlength="40" placeholder="留空则使用数据目录名" autocomplete="off" /></div>' +
      '<div class="form-field"><label for="i-projectKey">数据目录</label>' +
      '<input class="input mono" id="i-projectKey" type="text" maxlength="40" placeholder="留空则由文件名自动推导" autocomplete="off" spellcheck="false" /></div>' +
      '<div class="form-field"><label for="i-alias">别名 alias</label>' +
      '<input class="input mono" id="i-alias" type="text" maxlength="40" placeholder="留空则读取密钥库中的第一个条目" autocomplete="off" spellcheck="false" /></div>' +
      '<div class="form-field full"><div class="preview-box">' +
      '<div class="preview-title">' + I.folder + '<span>导入后的位置</span></div>' +
      '<div class="preview-line" id="i-preview-jks"></div>' +
      '<div class="preview-line" id="i-preview-props"></div>' +
      '</div></div>' +
      '</div></div>' +
      '</div>' +
      '<div class="modal-foot">' +
      '<button type="button" class="btn btn-ghost" data-modal-close>取消</button>' +
      '<button type="submit" class="btn btn-primary" id="btnImpSubmit">' + I.download + '<span>导入证书</span></button>' +
      '</div>' +
      '</form>';

    openModal(html);

    const el = function (id) {
      return document.getElementById(id);
    };
    const sourceEl = el('i-source');
    const nameEl = el('i-name');
    const keyEl = el('i-projectKey');
    const errBox = el('impError');
    const touched = { name: false, key: false };

    function updatePreview() {
      const src = sourceEl.value.trim();
      const stem = baseName(src).replace(/\.[^.]+$/, '');
      const key = keyEl.value.trim() || deriveKeyFromFile(src);
      const keyPh = key ? 'ph' : 'ph todo';
      const stemPh = stem ? 'ph' : 'ph todo';
      el('i-preview-jks').innerHTML =
        'data/<span class="' + keyPh + '">' + esc(key || '数据目录') + '</span>/keystore/<span class="' + stemPh + '">' + esc(stem || '文件名') + '</span>.jks';
      el('i-preview-props').innerHTML =
        'data/<span class="' + keyPh + '">' + esc(key || '数据目录') + '</span>/keystore.properties';
    }
    updatePreview();

    function autoFill() {
      const derived = deriveKeyFromFile(sourceEl.value);
      if (!derived) {
        updatePreview();
        return;
      }
      if (!touched.key && !keyEl.value.trim()) keyEl.value = derived;
      if (!touched.name && !nameEl.value.trim()) nameEl.value = derived;
      updatePreview();
    }

    sourceEl.addEventListener('input', updatePreview);
    sourceEl.addEventListener('change', autoFill);
    nameEl.addEventListener('input', function () {
      touched.name = true;
    });
    keyEl.addEventListener('input', function () {
      touched.key = true;
      updatePreview();
    });

    el('btnPickSource').addEventListener('click', async function () {
      try {
        const p = await api('PickKeystoreFile');
        if (p) {
          sourceEl.value = p;
          autoFill();
        }
      } catch (err) {
        toast(errMsg(err), 'error');
      }
    });

    function showError(msg) {
      errBox.querySelector('span').textContent = msg;
      errBox.classList.remove('hidden');
      errBox.scrollIntoView({ block: 'nearest' });
    }

    el('impForm').addEventListener('submit', async function (e) {
      e.preventDefault();
      errBox.classList.add('hidden');

      const req = {
        sourcePath: sourceEl.value.trim(),
        name: nameEl.value.trim(),
        projectKey: keyEl.value.trim(),
        alias: el('i-alias').value.trim(),
        storePassword: el('i-storePass').value,
        keyPassword: el('i-keyPass').value,
      };
      if (!req.sourcePath) return showError('请选择要导入的密钥库文件');
      if (!req.storePassword) return showError('请填写已有密钥库的存储密码');

      const btn = el('btnImpSubmit');
      const orig = btn.innerHTML;
      btn.disabled = true;
      btn.innerHTML = I.clock + '<span>正在读取密钥库…</span>';
      try {
        const cert = await api('ImportCertificate', req);
        closeModal();
        toast('已导入证书「' + cert.name + '」');
        await refresh();
        openDrawer(cert.id);
      } catch (err) {
        showError(errMsg(err));
        btn.disabled = false;
        btn.innerHTML = orig;
      }
    });

    setTimeout(function () {
      sourceEl.focus();
    }, 40);
  }

  /* ---------------------------------------------------------- 设置弹窗 */

  function openSettingsModal() {
    const ov = state.overview || {};
    const ktState = ov.keytoolPath && !ov.keytoolError
      ? '可用'
      : (ov.keytoolError ? ov.keytoolError : '未检测到 keytool');

    const html =
      '<div class="modal-head">' +
      '<div><h3 class="modal-title">设置</h3>' +
      '<p class="modal-desc">配置 keytool 的查找方式，查看数据目录与数据库位置。</p></div>' +
      '<button class="icon-btn" data-modal-close title="关闭">' + I.x + '</button>' +
      '</div>' +
      '<div class="modal-body">' +
      '<div class="form-section">' +
      '<div class="form-title">JDK keytool</div>' +
      '<div class="kv-row"><div class="kv-label">当前路径</div><div class="kv-value">' + esc(ov.keytoolPath || '未找到') + '</div></div>' +
      '<div class="kv-row"><div class="kv-label">状态</div><div class="kv-value">' + esc(ov.keytoolVersion ? ktState + ' · ' + ov.keytoolVersion : ktState) + '</div></div>' +
      '<div class="form-field" style="margin-top:4px"><label for="s-kt">自定义 keytool 路径</label>' +
      '<div class="input-with-btn"><input class="input mono" id="s-kt" type="text" placeholder="留空则自动检测（KEYTOOL_PATH → JAVA_HOME → PATH）" value="' + esc(ov.keytoolOverride || '') + '" autocomplete="off" spellcheck="false" />' +
      '<button type="button" class="btn btn-ghost btn-sm" id="btnPickKt">' + I.folderOpen + '<span>浏览…</span></button></div>' +
      '<div class="hint">可填写 keytool.exe、其所在 bin 目录或 JDK 根目录。保存前会实际运行一次 keytool 校验路径是否可用。</div></div>' +
      '<div class="form-error hidden" id="setError">' + I.alertCircle + '<span></span></div>' +
      '</div>' +
      '<div class="form-section">' +
      '<div class="form-title">存储位置</div>' +
      '<div class="kv-row"><div class="kv-label">数据目录</div><div class="kv-value">' + esc(ov.dataDir || '—') + '</div><button type="button" class="mini-btn" id="btnSetOpenData">打开</button></div>' +
      '<div class="kv-row"><div class="kv-label">数据库文件</div><div class="kv-value">' + esc(ov.dbPath || '—') + '</div></div>' +
      '<div class="hint">数据目录固定为软件 exe 所在目录下的 data（不可修改）。所有证书记录保存在 data/keystore.db；每个证书在 data/&lt;数据目录&gt;/ 下拥有独立的 jks 与 keystore.properties。</div>' +
      '</div>' +
      '</div>' +
      '<div class="modal-foot">' +
      '<button type="button" class="btn btn-ghost" id="btnResetKt">恢复自动检测</button>' +
      '<button type="button" class="btn btn-primary" id="btnSaveKt">保存</button>' +
      '</div>';

    openModal(html);

    const el = function (id) {
      return document.getElementById(id);
    };
    const input = el('s-kt');
    const errBox = el('setError');

    function showError(msg) {
      errBox.querySelector('span').textContent = msg;
      errBox.classList.remove('hidden');
    }

    el('btnPickKt').addEventListener('click', async function () {
      try {
        const p = await api('PickKeytoolFile');
        if (p) input.value = p;
      } catch (err) {
        toast(errMsg(err), 'error');
      }
    });

    el('btnSetOpenData').addEventListener('click', async function () {
      try {
        await api('OpenFolder', '');
      } catch (err) {
        toast(errMsg(err), 'error');
      }
    });

    async function save(path, okMsg) {
      errBox.classList.add('hidden');
      const btnSave = el('btnSaveKt');
      const btnReset = el('btnResetKt');
      btnSave.disabled = true;
      btnReset.disabled = true;
      try {
        state.overview = await api('SaveKeytoolPath', path);
        render();
        openSettingsModal();
        toast(okMsg);
      } catch (err) {
        showError(errMsg(err));
        btnSave.disabled = false;
        btnReset.disabled = false;
      }
    }

    el('btnSaveKt').addEventListener('click', function () {
      save(input.value.trim(), 'keytool 路径已保存');
    });
    el('btnResetKt').addEventListener('click', function () {
      save('', '已恢复自动检测 keytool');
    });
  }

  /* ---------------------------------------------------------- 删除确认弹窗 */

  function openDeleteModal(c) {
    const html =
      '<div class="modal-head">' +
      '<div><h3 class="modal-title">删除证书</h3>' +
      '<p class="modal-desc">确定要删除证书「' + esc(c.name) + '」吗？此操作不可撤销。</p></div>' +
      '<button class="icon-btn" data-modal-close title="关闭">' + I.x + '</button>' +
      '</div>' +
      '<div class="modal-body">' +
      '<div class="del-list">' +
      '<div>data/' + esc(c.storeFile) + (c.fileExists ? '' : '（文件已缺失）') + '</div>' +
      '<div>data/' + esc(c.propsFile) + (c.propsExists ? '' : '（文件已缺失）') + '</div>' +
      '</div>' +
      '<label class="checkbox"><input type="checkbox" id="delFiles" checked /><span>同时删除磁盘上的 jks 与 keystore.properties 文件</span></label>' +
      '<div class="hint" style="margin-top:-8px">不勾选则仅移除管理器中的记录（磁盘文件保留，但密码等登记信息将丢失）。</div>' +
      '<div class="form-error hidden" id="delError">' + I.alertCircle + '<span></span></div>' +
      '</div>' +
      '<div class="modal-foot">' +
      '<button type="button" class="btn btn-ghost" data-modal-close>取消</button>' +
      '<button type="button" class="btn btn-danger" id="btnDelConfirm">' + I.trash + '<span>删除证书</span></button>' +
      '</div>';

    openModal(html);

    const btn = document.getElementById('btnDelConfirm');
    const errBox = document.getElementById('delError');
    btn.addEventListener('click', async function () {
      errBox.classList.add('hidden');
      const deleteFiles = document.getElementById('delFiles').checked;
      btn.disabled = true;
      try {
        await api('DeleteCertificate', c.id, deleteFiles);
        closeModal();
        if (state.drawerId === c.id) closeDrawer();
        toast('已删除证书「' + c.name + '」' + (deleteFiles ? '' : '（磁盘文件已保留）'));
        await refresh();
      } catch (err) {
        errBox.querySelector('span').textContent = errMsg(err);
        errBox.classList.remove('hidden');
        btn.disabled = false;
      }
    });
  }

  /* ---------------------------------------------------------- 数据刷新 */

  async function refresh() {
    try {
      state.overview = await api('GetOverview');
    } catch (e) {
      toast('刷新失败：' + errMsg(e), 'error');
      return;
    }
    render();
  }

  /* ---------------------------------------------------------- 事件绑定 */

  function bindEvents() {
    // 侧边栏筛选
    els.nav.addEventListener('click', function (e) {
      const btn = e.target.closest('.nav-item');
      if (!btn) return;
      state.filter = btn.dataset.filter;
      render();
    });

    // 统计卡片筛选
    els.stats.addEventListener('click', function (e) {
      const card = e.target.closest('.stat-card');
      if (!card) return;
      state.filter = card.dataset.filter;
      render();
    });

    // 搜索
    els.search.addEventListener('input', function () {
      state.search = els.search.value;
      els.searchClear.classList.toggle('hidden', !els.search.value);
      if (state.overview) renderList(state.overview);
    });
    els.searchClear.addEventListener('click', function () {
      els.search.value = '';
      state.search = '';
      els.searchClear.classList.add('hidden');
      if (state.overview) renderList(state.overview);
      els.search.focus();
    });

    // 顶部按钮
    els.btnNew.addEventListener('click', openGenerateModal);
    els.btnImport.addEventListener('click', openImportModal);
    els.btnSettings.addEventListener('click', openSettingsModal);
    els.btnOpenData.addEventListener('click', openDataDir);
    els.dataChip.addEventListener('click', openDataDir);

    async function openDataDir() {
      try {
        await api('OpenFolder', '');
      } catch (err) {
        toast(errMsg(err), 'error');
      }
    }

    // 证书列表
    els.list.addEventListener('click', async function (e) {
      const card = e.target.closest('.cert-card');
      if (!card) return;
      const id = Number(card.dataset.id);
      const c = findCert(id);
      if (!c) return;
      const actBtn = e.target.closest('[data-act]');
      if (actBtn) {
        e.stopPropagation();
        const act = actBtn.dataset.act;
        if (act === 'copy-props') {
          copyText(c.propertiesContent, 'keystore.properties 内容已复制');
        } else if (act === 'open-dir') {
          try {
            await api('OpenFolder', c.projectKey);
          } catch (err) {
            toast(errMsg(err), 'error');
          }
        } else {
          openDrawer(id);
        }
        return;
      }
      openDrawer(id);
    });

    els.list.addEventListener('keydown', function (e) {
      if (e.key !== 'Enter' && e.key !== ' ') return;
      const card = e.target.closest('.cert-card');
      if (!card) return;
      e.preventDefault();
      openDrawer(Number(card.dataset.id));
    });

    // 抽屉点击
    els.drawer.addEventListener('click', async function (e) {
      const btn = e.target.closest('[data-action]');
      if (!btn) return;
      const c = findCert(state.drawerId);
      if (!c) return;
      const act = btn.dataset.action;

      if (act === 'close') {
        closeDrawer();
      } else if (act === 'copy-props') {
        copyText(c.propertiesContent, 'keystore.properties 内容已复制');
      } else if (act === 'copy-path') {
        copyText(btn.dataset.path, '路径已复制');
      } else if (act === 'copy-pwd') {
        copyText(btn.dataset.kind === 'key' ? c.keyPassword : c.storePassword, '密码已复制');
      } else if (act === 'toggle-pwd') {
        const k = c.id + ':' + btn.dataset.kind;
        state.reveal[k] = !state.reveal[k];
        renderDrawer(c, false);
      } else if (act === 'rewrite') {
        try {
          await api('RewriteProperties', c.id);
          toast('keystore.properties 已重写');
          await refresh();
        } catch (err) {
          toast(errMsg(err), 'error');
        }
      } else if (act === 'refresh') {
        btn.disabled = true;
        try {
          await api('RefreshCertificate', c.id);
          toast('校验完成，证书信息已刷新');
          await refresh();
        } catch (err) {
          toast(errMsg(err), 'error');
          btn.disabled = false;
        }
      } else if (act === 'open-dir') {
        try {
          await api('OpenFolder', c.projectKey);
        } catch (err) {
          toast(errMsg(err), 'error');
        }
      } else if (act === 'delete') {
        openDeleteModal(c);
      }
    });

    els.backdrop.addEventListener('click', closeDrawer);

    // 弹窗通用点击：遮罩关闭 / 关闭按钮 / 密码显隐
    els.modal.addEventListener('click', function (e) {
      if (e.target === els.modal) {
        closeModal();
        return;
      }
      const closeBtn = e.target.closest('[data-modal-close]');
      if (closeBtn) {
        closeModal();
        return;
      }
      const eye = e.target.closest('[data-eye]');
      if (eye) {
        toggleEye(eye.dataset.eye, eye);
      }
    });

    // Esc：优先关闭弹窗，其次关闭抽屉
    document.addEventListener('keydown', function (e) {
      if (e.key !== 'Escape') return;
      if (state.modalOpen) {
        closeModal();
      } else if (state.drawerId !== null) {
        closeDrawer();
      }
    });
  }

  /* ---------------------------------------------------------- 启动 */

  async function init() {
    cacheEls();
    bindEvents();
    try {
      state.overview = await api('GetOverview');
    } catch (e) {
      state.overview = {
        certificates: [],
        stats: { total: 0, valid: 0, expiring: 0, expired: 0, missing: 0 },
        dataDir: '',
        dbPath: '',
        keytoolPath: '',
        keytoolVersion: '',
        keytoolError: '加载失败：' + errMsg(e),
        expiringDays: 90,
      };
      toast('加载失败：' + errMsg(e), 'error');
    }
    render();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();