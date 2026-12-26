'use strict';

(() => {
  const STORAGE_TOKEN = 'samba_media_token';
  const STORAGE_REFRESH = 'samba_media_refresh';
  const POLL_MS = 15000;
  const NO_REFRESH_PATHS = new Set([
    '/v1/auth/login',
    '/v1/auth/mfa/verify',
    '/v1/auth/refresh',
    '/v1/auth/logout',
  ]);

  const DEVICE_STATUS_LABELS = {
    online: 'En línea',
    stale: 'Sin señal',
    offline: 'Desconectado',
    unassigned: 'Sin asignar',
    retired: 'Retirado',
  };

  const COMMAND_STATUS_LABELS = {
    CREATED: 'Creado',
    VALIDATED: 'Validado',
    SIGNED: 'Firmado',
    QUEUED: 'En cola',
    DISPATCHED: 'Despachado',
    ACKED: 'Confirmado',
    RUNNING: 'En ejecución',
    SUCCEEDED: 'Completado',
    FAILED: 'Fallido',
    EXPIRED: 'Expirado',
    CANCELLED: 'Cancelado',
    VERIFIED: 'Verificado',
  };

  const RESULT_STATUS_LABELS = {
    SUCCEEDED: 'Completado',
    FAILED: 'Fallido',
    EXPIRED: 'Expirado',
    CANCELLED: 'Cancelado',
    DUPLICATE: 'Duplicado',
    EN_PROCESO: 'En proceso',
    VERIFIED: 'Verificado',
    RUNNING: 'En ejecución',
  };

  const COMMAND_TYPE_LABELS = {
    screenshot: 'Captura de pantalla',
    reboot: 'Reinicio',
  };

  const TERMINAL_COMMAND_STATUSES = new Set([
    'SUCCEEDED',
    'FAILED',
    'EXPIRED',
    'CANCELLED',
    'VERIFIED',
  ]);

  const CAPABILITY_LABELS = {
    heartbeat: 'Heartbeat',
    screenshot: 'Captura de pantalla',
    reboot: 'Reinicio',
  };

  const ERROR_MESSAGES = {
    invalid_credentials: 'Correo o contraseña incorrectos.',
    invalid_mfa: 'El código de verificación es incorrecto o expiró.',
    too_many_requests: 'Demasiados intentos. Espera un momento e inténtalo de nuevo.',
    mfa_setup_required: 'La cuenta requiere MFA configurado para poder iniciar sesión.',
    no_active_client: 'La cuenta no tiene un cliente activo asignado.',
    client_context_required: 'La cuenta no tiene un cliente activo seleccionado.',
    forbidden: 'No tienes permisos para realizar esta operación.',
    unauthorized: 'Tu sesión no es válida. Inicia sesión de nuevo.',
    not_found: 'El recurso no existe o no está en tu ámbito.',
    conflict: 'La operación entra en conflicto con el estado actual.',
    validation_error: 'Los datos enviados no son válidos.',
    unsupported_command: 'El dispositivo reporta que este comando no está soportado.',
    command_not_found: 'El comando ya no está disponible para este dispositivo.',
    duplicate: 'El comando ya fue procesado.',
    in_progress: 'El comando ya está en progreso.',
    invalid_state: 'El estado del comando no permite esa operación.',
  };

  function storageGet(key) {
    try {
      return sessionStorage.getItem(key) || '';
    } catch (_) {
      return '';
    }
  }

  function storageSet(key, value) {
    try {
      sessionStorage.setItem(key, value);
    } catch (_) {
      // Session storage can be unavailable in hardened browsers; the token
      // still works in memory for the current page.
    }
  }

  function storageRemove(key) {
    try {
      sessionStorage.removeItem(key);
    } catch (_) {
      // Ignore storage errors on logout.
    }
  }

  const state = {
    token: storageGet(STORAGE_TOKEN),
    refreshToken: storageGet(STORAGE_REFRESH),
    me: null,
    projects: [],
    sites: [],
    projectMap: new Map(),
    siteMap: new Map(),
    filters: {
      search: '',
      status: '',
      projectId: '',
      siteId: '',
      limit: 25,
      offset: 0,
    },
    devices: [],
    total: 0,
    loadedLimit: 25,
    loadedOffset: 0,
    devicesSeq: 0,
    detailSeq: 0,
    currentDeviceId: null,
    currentDevice: null,
    commands: [],
    audit: new Map(),
    screenshots: new Map(),
    mfaToken: '',
    commandIdempotencyKey: newUuid(),
    commandSubmitting: false,
    pollTimer: null,
  };

  let els = {};
  let flashTimer = null;
  let refreshPromise = null;

  function newUuid() {
    if (window.crypto && typeof window.crypto.randomUUID === 'function') {
      return window.crypto.randomUUID();
    }
    const bytes = new Uint8Array(16);
    if (window.crypto && typeof window.crypto.getRandomValues === 'function') {
      window.crypto.getRandomValues(bytes);
    } else {
      for (let i = 0; i < bytes.length; i += 1) {
        bytes[i] = Math.floor(Math.random() * 256);
      }
    }
    bytes[6] = (bytes[6] & 0x0f) | 0x40;
    bytes[8] = (bytes[8] & 0x3f) | 0x80;
    const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0'));
    return [
      hex.slice(0, 4).join(''),
      hex.slice(4, 6).join(''),
      hex.slice(6, 8).join(''),
      hex.slice(8, 10).join(''),
      hex.slice(10, 16).join(''),
    ].join('-');
  }

  function h(tag, attrs, ...children) {
    const node = document.createElement(tag);
    if (attrs) {
      for (const [key, value] of Object.entries(attrs)) {
        if (value === undefined || value === null || value === false) {
          continue;
        }
        if (key === 'class') {
          node.className = value;
        } else if (key === 'text') {
          node.textContent = String(value);
        } else if (key.startsWith('on') && typeof value === 'function') {
          node.addEventListener(key.slice(2).toLowerCase(), value);
        } else if (value === true) {
          node.setAttribute(key, '');
        } else {
          node.setAttribute(key, String(value));
        }
      }
    }
    for (const child of children.flat()) {
      if (child === undefined || child === null || child === false) {
        continue;
      }
      node.append(child instanceof Node ? child : document.createTextNode(String(child)));
    }
    return node;
  }

  function clearNode(node) {
    if (node) {
      node.replaceChildren();
    }
  }

  function focusElement(el) {
    if (!el) {
      return;
    }
    try {
      el.focus({ preventScroll: true });
    } catch (_) {
      el.focus();
    }
  }

  function showInlineError(el, message) {
    if (!el) {
      return;
    }
    el.textContent = message;
    el.hidden = false;
  }

  function hideInlineError(el) {
    if (!el) {
      return;
    }
    el.textContent = '';
    el.hidden = true;
  }

  function setBusy(button, busy, label) {
    if (!button) {
      return;
    }
    button.disabled = busy;
    button.textContent = label;
  }

  function flash(message, kind = 'info') {
    if (!els.flash) {
      return;
    }
    els.flash.textContent = message;
    els.flash.className = `flash flash-${kind}`;
    els.flash.hidden = false;
    if (flashTimer) {
      clearTimeout(flashTimer);
      flashTimer = null;
    }
    if (kind !== 'error') {
      flashTimer = setTimeout(() => {
        if (els.flash && els.flash.textContent === message) {
          els.flash.hidden = true;
        }
      }, 8000);
    }
  }

  function friendlyError(err) {
    if (!err) {
      return 'Error inesperado.';
    }
    if (err.code && ERROR_MESSAGES[err.code]) {
      return ERROR_MESSAGES[err.code];
    }
    if (err.message) {
      return err.message;
    }
    return 'Error inesperado.';
  }

  function apiError(resp, data) {
    const message = data && data.error && data.error.message
      ? data.error.message
      : `Error HTTP ${resp.status}`;
    const err = new Error(message);
    err.status = resp.status;
    err.code = data && data.error ? data.error.code || '' : '';
    err.requestId = data && data.error ? data.error.requestId || '' : '';
    return err;
  }

  async function readBody(resp) {
    const text = await resp.text();
    if (!text) {
      return null;
    }
    try {
      return JSON.parse(text);
    } catch (_) {
      return null;
    }
  }

  function setTokens(data) {
    if (data && data.accessToken) {
      state.token = data.accessToken;
      storageSet(STORAGE_TOKEN, data.accessToken);
    }
    if (data && data.refreshToken) {
      state.refreshToken = data.refreshToken;
      storageSet(STORAGE_REFRESH, data.refreshToken);
    }
  }

  async function refreshSession() {
    if (!state.refreshToken) {
      throw new Error('No hay token de renovación disponible.');
    }
    if (!refreshPromise) {
      refreshPromise = (async () => {
        let resp;
        try {
          resp = await fetch('/v1/auth/refresh', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
            body: JSON.stringify({ refreshToken: state.refreshToken }),
          });
        } catch (_) {
          const err = new Error('No se pudo conectar con la API. Revisa la conexión e inténtalo de nuevo.');
          err.network = true;
          throw err;
        }
        const data = await readBody(resp);
        if (!resp.ok) {
          throw apiError(resp, data);
        }
        setTokens(data);
        return data;
      })().finally(() => {
        refreshPromise = null;
      });
    }
    return refreshPromise;
  }

  async function api(path, options = {}) {
    const { method = 'GET', body, auth = true, retry = true } = options;
    const headers = { Accept: 'application/json' };
    if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
    }
    if (auth && state.token) {
      headers.Authorization = `Bearer ${state.token}`;
    }
    let resp;
    try {
      resp = await fetch(path, {
        method,
        headers,
        body: body !== undefined ? JSON.stringify(body) : undefined,
      });
    } catch (_) {
      const err = new Error('No se pudo conectar con la API. Revisa la conexión e inténtalo de nuevo.');
      err.network = true;
      throw err;
    }

    if (resp.status === 401 && auth && state.refreshToken && retry && !NO_REFRESH_PATHS.has(path)) {
      try {
        await refreshSession();
        return await api(path, { ...options, retry: false });
      } catch (refreshErr) {
        if (refreshErr && (refreshErr.status === 401 || refreshErr.status === 403)) {
          handleExpired();
        }
        throw refreshErr;
      }
    }

    const data = await readBody(resp);
    if (!resp.ok) {
      const err = apiError(resp, data);
      if (resp.status === 401 && auth) {
        handleExpired();
      }
      throw err;
    }
    return data;
  }

  async function fetchBinary(path, retry = true) {
    const headers = { Accept: 'image/png' };
    if (state.token) {
      headers.Authorization = `Bearer ${state.token}`;
    }
    let resp;
    try {
      resp = await fetch(path, { headers });
    } catch (_) {
      const err = new Error('No se pudo conectar con la API. Revisa la conexión e inténtalo de nuevo.');
      err.network = true;
      throw err;
    }
    if (resp.status === 401 && state.refreshToken && retry) {
      try {
        await refreshSession();
        return await fetchBinary(path, false);
      } catch (refreshErr) {
        if (refreshErr && (refreshErr.status === 401 || refreshErr.status === 403)) {
          handleExpired();
        }
        throw refreshErr;
      }
    }
    if (!resp.ok) {
      const data = await readBody(resp);
      const err = apiError(resp, data);
      if (resp.status === 401) {
        handleExpired();
      }
      throw err;
    }
    return resp.blob();
  }

  function blobToDataUrl(blob) {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => resolve(String(reader.result || ''));
      reader.onerror = () => reject(new Error('No se pudo leer la captura.'));
      reader.readAsDataURL(blob);
    });
  }

  function extractScreenshotId(output) {
    if (!output || typeof output !== 'object') {
      return '';
    }
    const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
    if (typeof output.screenshotId === 'string' && uuidPattern.test(output.screenshotId)) {
      return output.screenshotId;
    }
    if (typeof output.url === 'string') {
      const match = output.url.match(/\/v1\/screenshots\/([0-9a-f-]{36})$/i);
      if (match && uuidPattern.test(match[1])) {
        return match[1];
      }
    }
    return '';
  }

  function paintScreenshot(container, entry) {
    clearNode(container);
    if (entry.status === 'loaded') {
      container.append(h('img', {
        class: 'screenshot-image',
        src: entry.dataUrl,
        alt: 'Captura de pantalla del dispositivo',
        'data-screenshot-image': entry.screenshotId,
      }));
      container.append(h('p', { class: 'muted screenshot-caption' }, 'Captura PNG reportada por el agente.'));
    } else if (entry.status === 'error') {
      container.append(h('p', { class: 'error', role: 'alert' }, `No se pudo cargar la captura: ${entry.error}`));
    } else {
      container.append(h('p', { class: 'muted' }, 'Cargando captura…'));
    }
  }

  function renderScreenshot(container, screenshotId) {
    const existing = state.screenshots.get(screenshotId);
    if (existing) {
      paintScreenshot(container, existing);
      return;
    }
    const entry = { screenshotId, status: 'loading', dataUrl: '', error: '' };
    state.screenshots.set(screenshotId, entry);
    paintScreenshot(container, entry);
    fetchBinary(`/v1/screenshots/${encodeURIComponent(screenshotId)}`)
      .then((blob) => blobToDataUrl(blob))
      .then((dataUrl) => {
        entry.status = 'loaded';
        entry.dataUrl = dataUrl;
        if (container.isConnected) {
          paintScreenshot(container, entry);
        }
      })
      .catch((err) => {
        entry.status = 'error';
        entry.error = friendlyError(err);
        if (container.isConnected) {
          paintScreenshot(container, entry);
        }
      });
  }

  function hasPerm(perm) {
    return Boolean(
      state.me
      && Array.isArray(state.me.permissions)
      && state.me.permissions.includes(perm),
    );
  }

  function clearSession() {
    state.token = '';
    state.refreshToken = '';
    state.me = null;
    state.projects = [];
    state.sites = [];
    state.projectMap = new Map();
    state.siteMap = new Map();
    state.devices = [];
    state.total = 0;
    state.devicesSeq += 1;
    state.detailSeq += 1;
    state.currentDevice = null;
    state.currentDeviceId = null;
    state.commands = [];
    state.audit.clear();
    state.screenshots.clear();
    state.mfaToken = '';
    state.commandSubmitting = false;
    stopPolling();
    storageRemove(STORAGE_TOKEN);
    storageRemove(STORAGE_REFRESH);
  }

  function handleExpired(message = 'Tu sesión expiró. Inicia sesión de nuevo.') {
    clearSession();
    showLogin(message);
  }

  function cacheElements() {
    const byId = (id) => document.getElementById(id);
    els = {
      flash: byId('flash'),
      loginView: byId('login-view'),
      loginForm: byId('login-form'),
      loginEmail: byId('login-email'),
      loginPassword: byId('login-password'),
      loginError: byId('login-error'),
      loginSubmit: byId('login-submit'),
      mfaForm: byId('mfa-form'),
      mfaCode: byId('mfa-code'),
      mfaError: byId('mfa-error'),
      mfaSubmit: byId('mfa-submit'),
      mfaCancel: byId('mfa-cancel'),
      sessionInfo: byId('session-info'),
      sessionUser: byId('session-user'),
      sessionRole: byId('session-role'),
      logoutBtn: byId('logout-btn'),
      listView: byId('list-view'),
      listTitle: byId('list-title'),
      listSummary: byId('list-summary'),
      listUpdated: byId('list-updated'),
      refreshDevices: byId('refresh-devices'),
      filters: byId('filters'),
      filterSearch: byId('filter-search'),
      filterStatus: byId('filter-status'),
      filterProject: byId('filter-project'),
      filterSite: byId('filter-site'),
      filterLimit: byId('filter-limit'),
      filterClear: byId('filter-clear'),
      listError: byId('list-error'),
      deviceEmpty: byId('device-empty'),
      deviceTableWrap: byId('device-table-wrap'),
      deviceTable: byId('device-table'),
      deviceRows: byId('device-rows'),
      pagePrev: byId('page-prev'),
      pageInfo: byId('page-info'),
      pageNext: byId('page-next'),
      detailView: byId('detail-view'),
      detailTitle: byId('detail-title'),
      detailSubtitle: byId('detail-subtitle'),
      detailUpdated: byId('detail-updated'),
      refreshDetail: byId('refresh-detail'),
      detailError: byId('detail-error'),
      deviceMeta: byId('device-meta'),
      deviceCapabilities: byId('device-capabilities'),
      commandCard: byId('command-card'),
      commandForm: byId('command-form'),
      commandType: byId('command-type'),
      commandTtl: byId('command-ttl'),
      screenshotFields: byId('screenshot-fields'),
      rebootFields: byId('reboot-fields'),
      rebootDelay: byId('reboot-delay'),
      rebootReason: byId('reboot-reason'),
      commandIdem: byId('command-idem'),
      commandSupportHint: byId('command-support-hint'),
      commandFormError: byId('command-form-error'),
      commandSubmit: byId('command-submit'),
      commandsCard: byId('commands-card'),
      refreshCommands: byId('refresh-commands'),
      commandReadOnly: byId('command-readonly'),
      noCommands: byId('no-commands'),
      commandsError: byId('commands-error'),
      commandList: byId('command-list'),
    };
  }

  function bindEvents() {
    els.loginForm.addEventListener('submit', handleLogin);
    els.mfaForm.addEventListener('submit', handleMfa);
    els.mfaCancel.addEventListener('click', handleMfaCancel);
    els.logoutBtn.addEventListener('click', handleLogout);

    els.refreshDevices.addEventListener('click', () => loadDevices());
    els.filters.addEventListener('submit', applyFilters);
    els.filterSearch.addEventListener('input', () => {
      state.filters.search = els.filterSearch.value.trim();
      if (!els.listView.hidden) {
        renderDeviceList();
      }
    });
    els.filterProject.addEventListener('change', () => {
      state.filters.projectId = els.filterProject.value;
      syncSiteOptions();
    });
    els.filterClear.addEventListener('click', clearFilters);

    els.pagePrev.addEventListener('click', () => {
      const nextOffset = Math.max(0, state.loadedOffset - state.loadedLimit);
      if (nextOffset === state.loadedOffset) {
        return;
      }
      state.filters.limit = state.loadedLimit;
      state.filters.offset = nextOffset;
      loadDevices();
    });
    els.pageNext.addEventListener('click', () => {
      const nextOffset = state.loadedOffset + state.loadedLimit;
      if (nextOffset >= state.total) {
        return;
      }
      state.filters.limit = state.loadedLimit;
      state.filters.offset = nextOffset;
      loadDevices();
    });

    els.refreshDetail.addEventListener('click', () => loadDetail());
    els.refreshCommands.addEventListener('click', () => loadCommands({ manual: true }));
    els.commandType.addEventListener('change', () => {
      hideInlineError(els.commandFormError);
      updateCommandForm();
    });
    els.commandForm.addEventListener('submit', submitCommand);

    window.addEventListener('hashchange', routeFromHash);
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'visible' && state.me) {
        pollTick();
      }
    });
  }

  function renderSession() {
    const user = state.me && state.me.user ? state.me.user : {};
    els.sessionUser.textContent = user.email || user.displayName || 'Usuario';
    const role = state.me && state.me.role ? state.me.role : 'sin rol';
    els.sessionRole.textContent = role;
    let clientId = state.me && state.me.activeClientId ? state.me.activeClientId : '';
    if (!clientId && state.me && Array.isArray(state.me.memberships)) {
      const membership = state.me.memberships.find((m) => m && m.clientId);
      if (membership) {
        clientId = membership.clientId;
      }
    }
    els.sessionRole.title = clientId ? `Cliente activo: ${clientId}` : 'Sin cliente activo';
    els.sessionInfo.hidden = false;
  }

  function showLogin(message = '') {
    stopPolling();
    if (els.loginPassword) {
      els.loginPassword.value = '';
    }
    if (els.mfaCode) {
      els.mfaCode.value = '';
    }
    els.sessionInfo.hidden = true;
    els.listView.hidden = true;
    els.detailView.hidden = true;
    els.loginView.hidden = false;
    clearNode(els.deviceRows);
    clearNode(els.deviceMeta);
    clearNode(els.deviceCapabilities);
    clearNode(els.commandList);
    els.deviceTableWrap.hidden = true;
    els.deviceEmpty.hidden = true;
    els.listSummary.textContent = '';
    els.listUpdated.textContent = '';
    els.detailUpdated.textContent = '';
    els.noCommands.hidden = true;
    hideInlineError(els.listError);
    hideInlineError(els.detailError);
    hideInlineError(els.commandsError);
    hideInlineError(els.commandFormError);
    hideInlineError(els.commandSupportHint);
    els.loginForm.hidden = false;
    els.mfaForm.hidden = true;
    state.mfaToken = '';
    hideInlineError(els.loginError);
    hideInlineError(els.mfaError);
    if (message) {
      showInlineError(els.loginError, message);
    }
    document.title = 'Iniciar sesión · Samba Media';
    focusElement(message ? els.loginEmail : (els.loginEmail.value ? els.loginPassword : els.loginEmail));
  }

  async function handleLogin(event) {
    event.preventDefault();
    hideInlineError(els.loginError);
    const email = els.loginEmail.value.trim();
    const password = els.loginPassword.value;
    if (!email || !password) {
      showInlineError(els.loginError, 'Correo y contraseña son obligatorios.');
      focusElement(!email ? els.loginEmail : els.loginPassword);
      return;
    }
    setBusy(els.loginSubmit, true, 'Entrando…');
    try {
      const data = await api('/v1/auth/login', {
        method: 'POST',
        body: { email, password },
        auth: false,
      });
      if (data && data.mfaRequired) {
        state.mfaToken = data.mfaToken || '';
        if (!state.mfaToken) {
          throw new Error('La API no devolvió el reto MFA.');
        }
        els.loginForm.hidden = true;
        els.mfaForm.hidden = false;
        els.mfaCode.value = '';
        focusElement(els.mfaCode);
        return;
      }
      if (!data || !data.accessToken) {
        throw new Error('Respuesta de inicio de sesión inválida.');
      }
      setTokens(data);
      els.loginPassword.value = '';
      state.mfaToken = '';
      const me = await api('/v1/auth/me');
      await startSession(me);
    } catch (err) {
      showInlineError(els.loginError, friendlyError(err));
      focusElement(els.loginEmail);
    } finally {
      setBusy(els.loginSubmit, false, 'Entrar');
    }
  }

  async function handleMfa(event) {
    event.preventDefault();
    hideInlineError(els.mfaError);
    const code = els.mfaCode.value.trim();
    if (!/^\d{6}$/.test(code)) {
      showInlineError(els.mfaError, 'Introduce un código de 6 dígitos.');
      focusElement(els.mfaCode);
      return;
    }
    if (!state.mfaToken) {
      handleMfaCancel();
      showInlineError(els.loginError, 'El reto MFA expiró. Inicia sesión de nuevo.');
      return;
    }
    setBusy(els.mfaSubmit, true, 'Verificando…');
    try {
      const data = await api('/v1/auth/mfa/verify', {
        method: 'POST',
        body: { mfaToken: state.mfaToken, code },
        auth: false,
      });
      setTokens(data);
      state.mfaToken = '';
      els.mfaCode.value = '';
      const me = await api('/v1/auth/me');
      await startSession(me);
    } catch (err) {
      showInlineError(els.mfaError, friendlyError(err));
      focusElement(els.mfaCode);
    } finally {
      setBusy(els.mfaSubmit, false, 'Verificar');
    }
  }

  function handleMfaCancel() {
    state.mfaToken = '';
    els.mfaForm.hidden = true;
    els.loginForm.hidden = false;
    els.mfaCode.value = '';
    hideInlineError(els.mfaError);
    hideInlineError(els.loginError);
    focusElement(els.loginEmail.value.trim() ? els.loginPassword : els.loginEmail);
  }

  async function handleLogout() {
    const hadToken = Boolean(state.token);
    stopPolling();
    try {
      if (hadToken) {
        await api('/v1/auth/logout', { method: 'POST' });
      }
    } catch (_) {
      // Logout is best effort; local credentials are always cleared.
    }
    clearSession();
    try {
      history.replaceState(null, '', window.location.pathname + window.location.search);
    } catch (_) {
      // Ignore history API failures.
    }
    showLogin();
    flash('Sesión cerrada.', 'success');
  }

  async function startSession(me) {
    state.me = me;
    renderSession();
    els.loginView.hidden = true;
    els.loginForm.hidden = false;
    els.mfaForm.hidden = true;
    els.flash.hidden = true;
    els.detailView.hidden = true;
    els.listView.hidden = false;
    els.listSummary.textContent = 'Cargando dispositivos…';
    await loadReferenceData();
    startPolling();
    routeFromHash();
  }

  async function loadReferenceData() {
    const jobs = [];
    if (hasPerm('projects:read')) {
      jobs.push(api('/v1/projects').then((data) => {
        state.projects = Array.isArray(data && data.projects) ? data.projects : [];
      }).catch(() => {
        state.projects = [];
      }));
    } else {
      state.projects = [];
    }
    if (hasPerm('sites:read')) {
      jobs.push(api('/v1/sites').then((data) => {
        state.sites = Array.isArray(data && data.sites) ? data.sites : [];
      }).catch(() => {
        state.sites = [];
      }));
    } else {
      state.sites = [];
    }
    await Promise.all(jobs);
    rebuildReferenceMaps();
    populateFilterSelects();
  }

  function rebuildReferenceMaps() {
    state.projectMap = new Map(state.projects.map((p) => [p.id, p.name || p.id]));
    state.siteMap = new Map(state.sites.map((s) => [s.id, s.name || s.id]));
  }

  function projectName(id) {
    if (!id) {
      return 'Sin proyecto';
    }
    return state.projectMap.get(id) || id;
  }

  function siteName(id) {
    if (!id) {
      return 'Sin sitio';
    }
    return state.siteMap.get(id) || id;
  }

  function populateFilterSelects() {
    const currentProject = state.filters.projectId;
    clearNode(els.filterProject);
    els.filterProject.append(h('option', { value: '' }, 'Todos'));
    const projects = state.projects.slice().sort((a, b) => String(a.name || '').localeCompare(String(b.name || '')));
    for (const project of projects) {
      els.filterProject.append(h('option', { value: project.id }, project.name || project.id));
    }
    if (projects.some((p) => p.id === currentProject)) {
      els.filterProject.value = currentProject;
    } else {
      els.filterProject.value = '';
      state.filters.projectId = '';
    }
    syncSiteOptions();
    els.filterStatus.value = state.filters.status || '';
    els.filterLimit.value = String(state.filters.limit || 25);
    els.filterSearch.value = state.filters.search || '';
  }

  function syncSiteOptions() {
    const projectId = els.filterProject.value;
    state.filters.projectId = projectId;
    const previousSite = state.filters.siteId;
    clearNode(els.filterSite);
    els.filterSite.append(h('option', { value: '' }, 'Todos'));
    const sites = state.sites
      .filter((site) => !projectId || site.projectId === projectId)
      .slice()
      .sort((a, b) => String(a.name || '').localeCompare(String(b.name || '')));
    for (const site of sites) {
      els.filterSite.append(h('option', { value: site.id }, site.name || site.id));
    }
    if (sites.some((site) => site.id === previousSite)) {
      els.filterSite.value = previousSite;
    } else {
      els.filterSite.value = '';
    }
    state.filters.siteId = els.filterSite.value;
  }

  function applyFilters(event) {
    event.preventDefault();
    state.filters.status = els.filterStatus.value;
    state.filters.projectId = els.filterProject.value;
    state.filters.siteId = els.filterSite.value;
    state.filters.limit = Number.parseInt(els.filterLimit.value, 10) || 25;
    state.filters.search = els.filterSearch.value.trim();
    state.filters.offset = 0;
    loadDevices();
  }

  function clearFilters() {
    state.filters = {
      search: '',
      status: '',
      projectId: '',
      siteId: '',
      limit: 25,
      offset: 0,
    };
    els.filterSearch.value = '';
    els.filterStatus.value = '';
    els.filterProject.value = '';
    els.filterLimit.value = '25';
    syncSiteOptions();
    loadDevices();
  }

  function formatDateTime(value) {
    if (!value) {
      return '—';
    }
    const date = value instanceof Date ? value : new Date(value);
    if (Number.isNaN(date.getTime())) {
      return '—';
    }
    try {
      return new Intl.DateTimeFormat('es', {
        dateStyle: 'medium',
        timeStyle: 'medium',
      }).format(date);
    } catch (_) {
      return date.toLocaleString();
    }
  }

  function relativeTime(date) {
    const diffMs = Math.max(0, Date.now() - date.getTime());
    const seconds = Math.floor(diffMs / 1000);
    if (seconds < 5) {
      return 'ahora mismo';
    }
    if (seconds < 60) {
      return `hace ${seconds} s`;
    }
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) {
      return `hace ${minutes} min`;
    }
    const hours = Math.floor(minutes / 60);
    if (hours < 24) {
      return `hace ${hours} h`;
    }
    const days = Math.floor(hours / 24);
    if (days < 7) {
      return `hace ${days} d`;
    }
    return formatDateTime(date);
  }

  function timeEl(value, emptyLabel = '—') {
    if (!value) {
      return h('span', { class: 'muted' }, emptyLabel);
    }
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) {
      return h('span', { class: 'muted' }, emptyLabel);
    }
    return h(
      'time',
      { datetime: date.toISOString(), title: formatDateTime(date) },
      relativeTime(date),
    );
  }

  function updatedLabel() {
    let clock;
    try {
      clock = new Intl.DateTimeFormat('es', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      }).format(new Date());
    } catch (_) {
      clock = new Date().toLocaleTimeString();
    }
    return `Actualizado ${clock}`;
  }

  function statusBadge(status, labels) {
    const raw = status || 'unknown';
    const slug = String(raw).toLowerCase().replace(/[^a-z0-9_-]/g, '');
    const label = labels && labels[raw] ? labels[raw] : raw;
    return h('span', { class: `badge status-${slug}`, title: String(raw) }, label);
  }

  function shortId(value, size = 8) {
    if (!value) {
      return '—';
    }
    const text = String(value);
    if (text.length <= size * 2) {
      return text;
    }
    return `${text.slice(0, size)}…${text.slice(-4)}`;
  }

  function formatJson(value) {
    if (value === undefined || value === null) {
      return '';
    }
    if (typeof value === 'string') {
      return value;
    }
    try {
      return JSON.stringify(value, null, 2);
    } catch (_) {
      return String(value);
    }
  }

  function truncateText(value, max) {
    const text = String(value);
    if (text.length <= max) {
      return text;
    }
    return `${text.slice(0, max)}\n… (${text.length - max} caracteres más)`;
  }

  function routeFromHash() {
    if (!state.me) {
      return;
    }
    const hash = window.location.hash || '';
    const match = /^#\/devices\/([0-9a-fA-F-]{36})$/.exec(hash);
    if (match) {
      openDevice(match[1]);
      return;
    }
    if (hash && hash !== '#/' && hash !== '#') {
      try {
        history.replaceState(null, '', `${window.location.pathname}${window.location.search}#/`);
      } catch (_) {
        // Ignore history API failures.
      }
    }
    showListView();
  }

  function showListView() {
    state.currentDeviceId = null;
    state.currentDevice = null;
    state.commands = [];
    state.audit.clear();
    state.detailSeq += 1;
    els.loginView.hidden = true;
    els.detailView.hidden = true;
    els.listView.hidden = false;
    els.sessionInfo.hidden = !state.me;
    document.title = 'Dispositivos · Samba Media';
    focusElement(els.listTitle);
    loadDevices();
  }

  async function loadDevices({ silent = false } = {}) {
    const seq = ++state.devicesSeq;
    if (!hasPerm('devices:read')) {
      els.deviceTableWrap.hidden = true;
      els.deviceEmpty.hidden = false;
      els.deviceEmpty.textContent = 'Tu rol no permite consultar dispositivos.';
      els.listSummary.textContent = 'Sin permiso de lectura';
      showInlineError(els.listError, 'No tienes el permiso devices:read.');
      return;
    }
    const filters = state.filters;
    const params = new URLSearchParams();
    if (filters.status) {
      params.set('status', filters.status);
    }
    if (filters.projectId) {
      params.set('projectId', filters.projectId);
    }
    if (filters.siteId) {
      params.set('siteId', filters.siteId);
    }
    params.set('limit', String(filters.limit));
    params.set('offset', String(filters.offset));

    if (!silent) {
      hideInlineError(els.listError);
      els.listUpdated.textContent = 'Actualizando…';
      els.deviceTable.setAttribute('aria-busy', 'true');
    }
    try {
      const data = await api(`/v1/devices?${params.toString()}`);
      if (seq !== state.devicesSeq || state.currentDeviceId) {
        return;
      }
      state.devices = Array.isArray(data && data.devices) ? data.devices : [];
      state.total = data && typeof data.total === 'number' ? data.total : state.devices.length;
      state.loadedLimit = data && typeof data.limit === 'number' ? data.limit : filters.limit;
      state.loadedOffset = data && typeof data.offset === 'number' ? data.offset : filters.offset;
      hideInlineError(els.listError);
      renderDeviceList();
      els.listUpdated.textContent = updatedLabel();
    } catch (err) {
      if (seq !== state.devicesSeq || state.currentDeviceId || err.status === 401) {
        return;
      }
      if (!silent) {
        showInlineError(els.listError, friendlyError(err));
        els.listUpdated.textContent = '';
      }
    } finally {
      if (seq === state.devicesSeq) {
        els.deviceTable.setAttribute('aria-busy', 'false');
      }
    }
  }

  function deviceHaystack(device) {
    return [
      device.id,
      device.name,
      device.os,
      device.arch,
      device.agentVersion,
      device.playerVersion,
      device.protocolVersion,
      device.status,
      DEVICE_STATUS_LABELS[device.status],
      projectName(device.projectId),
      siteName(device.siteId),
    ].filter(Boolean).join(' ').toLowerCase();
  }

  function renderDeviceRow(device) {
    const tr = h('tr', {});
    tr.append(h('td', {}, statusBadge(device.status, DEVICE_STATUS_LABELS)));

    const nameCell = h('td', {});
    nameCell.append(
      h('a', { class: 'device-link', href: `#/devices/${encodeURIComponent(device.id)}` }, device.name || 'Sin nombre'),
    );
    nameCell.append(h('span', { class: 'cell-sub' }, device.id));
    tr.append(nameCell);

    tr.append(h('td', {}, `${device.os || '—'} / ${device.arch || '—'}`));
    tr.append(h('td', {}, device.agentVersion || '—'));

    const locationCell = h('td', {});
    locationCell.append(document.createTextNode(projectName(device.projectId)));
    locationCell.append(h('span', { class: 'cell-sub' }, siteName(device.siteId)));
    tr.append(locationCell);

    tr.append(h('td', {}, timeEl(device.lastSeen, 'Nunca')));

    const actionCell = h('td', {});
    actionCell.append(h(
      'a',
      {
        class: 'btn btn-secondary btn-small',
        href: `#/devices/${encodeURIComponent(device.id)}`,
        'aria-label': `Ver detalle de ${device.name || 'dispositivo'}`,
      },
      'Ver detalle',
    ));
    tr.append(actionCell);
    return tr;
  }

  function renderDeviceList() {
    const total = state.total;
    const offset = state.loadedOffset;
    const loaded = state.devices;
    const search = state.filters.search.trim().toLowerCase();
    const filtered = search
      ? loaded.filter((device) => deviceHaystack(device).includes(search))
      : loaded;

    let summary;
    if (total === 0) {
      summary = '0 dispositivos';
    } else {
      const start = loaded.length === 0 ? offset : offset + 1;
      const end = offset + loaded.length;
      summary = `Mostrando ${start}–${end} de ${total} dispositivo${total === 1 ? '' : 's'}`;
    }
    if (search) {
      summary += ` · ${filtered.length} coincidencia${filtered.length === 1 ? '' : 's'} en esta página`;
    }
    els.listSummary.textContent = summary;

    clearNode(els.deviceRows);
    if (filtered.length === 0) {
      els.deviceTableWrap.hidden = true;
      els.deviceEmpty.hidden = false;
      els.deviceEmpty.textContent = total === 0
        ? 'No hay dispositivos para los filtros seleccionados.'
        : 'Ningún dispositivo de esta página coincide con la búsqueda.';
    } else {
      els.deviceEmpty.hidden = true;
      els.deviceTableWrap.hidden = false;
      for (const device of filtered) {
        els.deviceRows.append(renderDeviceRow(device));
      }
    }

    if (total === 0) {
      els.pageInfo.textContent = '0 de 0';
    } else {
      const start = loaded.length === 0 ? offset : offset + 1;
      const end = offset + loaded.length;
      els.pageInfo.textContent = `${start}–${end} de ${total}`;
    }
    els.pagePrev.disabled = offset <= 0;
    els.pageNext.disabled = loaded.length === 0 || offset + loaded.length >= total;
  }

  function openDevice(id) {
    const changed = state.currentDeviceId !== id;
    state.currentDeviceId = id;
    if (changed) {
      state.currentDevice = null;
      state.commands = [];
      state.audit.clear();
      state.commandSubmitting = false;
      state.commandIdempotencyKey = newUuid();
    }
    els.loginView.hidden = true;
    els.listView.hidden = true;
    els.detailView.hidden = false;
    els.sessionInfo.hidden = !state.me;

    if (changed) {
      document.title = 'Dispositivo · Samba Media';
      els.detailTitle.textContent = 'Detalle de dispositivo';
      els.detailSubtitle.textContent = id;
      els.detailUpdated.textContent = '';
      hideInlineError(els.detailError);
      hideInlineError(els.commandFormError);
      hideInlineError(els.commandsError);
      hideInlineError(els.commandSupportHint);
      clearNode(els.deviceMeta);
      clearNode(els.deviceCapabilities);
      clearNode(els.commandList);
      els.noCommands.hidden = true;
      els.commandReadOnly.hidden = true;
      els.commandCard.hidden = true;
      els.commandsCard.hidden = true;
      els.commandIdem.textContent = state.commandIdempotencyKey;
      els.deviceMeta.append(h('dt', {}, 'Estado'), h('dd', { class: 'muted' }, 'Cargando dispositivo…'));
      focusElement(els.detailTitle);
    }
    loadDetail();
  }

  async function loadDetail({ silent = false } = {}) {
    const id = state.currentDeviceId;
    if (!id) {
      return;
    }
    if (!hasPerm('devices:read')) {
      showInlineError(els.detailError, 'No tienes el permiso devices:read.');
      return;
    }
    const seq = ++state.detailSeq;
    const canReadCommands = hasPerm('commands:read');
    if (!silent) {
      els.detailUpdated.textContent = 'Actualizando…';
    }
    try {
      const [device, commandData] = await Promise.all([
        api(`/v1/devices/${encodeURIComponent(id)}`),
        canReadCommands
          ? api(`/v1/commands?deviceId=${encodeURIComponent(id)}`)
          : Promise.resolve({ commands: [] }),
      ]);
      if (seq !== state.detailSeq || state.currentDeviceId !== id) {
        return;
      }
      state.currentDevice = device;
      state.commands = canReadCommands && Array.isArray(commandData && commandData.commands)
        ? commandData.commands
        : [];
      hideInlineError(els.detailError);
      hideInlineError(els.commandsError);
      renderDetail();
      els.detailUpdated.textContent = updatedLabel();
    } catch (err) {
      if (seq !== state.detailSeq || state.currentDeviceId !== id || err.status === 401) {
        return;
      }
      if (!silent) {
        showInlineError(els.detailError, friendlyError(err));
        els.detailUpdated.textContent = '';
      }
    }
  }

  async function loadCommands({ manual = false } = {}) {
    const id = state.currentDeviceId;
    if (!id || !hasPerm('commands:read')) {
      return;
    }
    const seq = ++state.detailSeq;
    hideInlineError(els.commandsError);
    if (manual) {
      els.detailUpdated.textContent = 'Actualizando…';
    }
    try {
      const data = await api(`/v1/commands?deviceId=${encodeURIComponent(id)}`);
      if (seq !== state.detailSeq || state.currentDeviceId !== id) {
        return;
      }
      state.commands = Array.isArray(data && data.commands) ? data.commands : [];
      renderCommands();
      els.detailUpdated.textContent = updatedLabel();
    } catch (err) {
      if (seq !== state.detailSeq || state.currentDeviceId !== id || err.status === 401) {
        return;
      }
      showInlineError(els.commandsError, friendlyError(err));
      els.detailUpdated.textContent = '';
    }
  }

  function renderDetail() {
    const device = state.currentDevice;
    if (!device) {
      return;
    }
    els.detailTitle.textContent = device.name || 'Dispositivo';
    els.detailSubtitle.textContent = `ID ${device.id}`;
    document.title = `${device.name || 'Dispositivo'} · Samba Media`;
    renderDeviceMeta(device);
    renderCapabilities(device);
    renderCommandFormState();
    renderCommands();
  }

  function renderDeviceMeta(device) {
    clearNode(els.deviceMeta);
    const add = (label, ...value) => {
      els.deviceMeta.append(h('dt', {}, label), h('dd', {}, ...value));
    };
    add('Estado', statusBadge(device.status, DEVICE_STATUS_LABELS));
    add('ID', h('code', {}, device.id));
    add('Proyecto', projectName(device.projectId));
    add('Sitio', siteName(device.siteId));
    add('Sistema operativo', device.os || '—');
    add('Arquitectura', device.arch || '—');
    add('Versión del agente', device.agentVersion || '—');
    add('Versión del player', device.playerVersion || '—');
    add('Protocolo', device.protocolVersion || '—');
    add('Último heartbeat', timeEl(device.lastSeen, 'Nunca'));
    add('Registrado', formatDateTime(device.createdAt));
  }

  function renderCapabilities(device) {
    clearNode(els.deviceCapabilities);
    const caps = device.capabilities;
    if (!caps || typeof caps !== 'object' || Array.isArray(caps) || Object.keys(caps).length === 0) {
      els.deviceCapabilities.append(h('li', { class: 'muted' }, 'Sin capabilities reportadas.'));
      return;
    }
    const keys = Object.keys(caps).sort();
    for (const key of keys) {
      const raw = caps[key];
      let valueNode;
      if (raw && typeof raw === 'object' && typeof raw.supported === 'boolean') {
        valueNode = raw.supported
          ? h('span', { class: 'badge status-online' }, 'Soportado')
          : h('span', { class: 'badge status-offline' }, 'No soportado');
      } else {
        valueNode = h('span', { class: 'muted' }, formatJson(raw));
      }
      els.deviceCapabilities.append(h(
        'li',
        {},
        h('span', {}, CAPABILITY_LABELS[key] || key),
        valueNode,
      ));
    }
  }

  function capabilitySupported(caps, type) {
    if (!caps || typeof caps !== 'object') {
      return true;
    }
    for (const key of [type, `device.${type}`]) {
      const entry = caps[key];
      if (entry && typeof entry === 'object' && typeof entry.supported === 'boolean') {
        return entry.supported;
      }
    }
    return true;
  }

  function renderCommandFormState() {
    const canWrite = hasPerm('commands:write');
    const canRead = hasPerm('commands:read');
    els.commandCard.hidden = !canWrite || !state.currentDevice;
    els.commandsCard.hidden = !canRead || !state.currentDevice;
    if (canWrite && state.currentDevice) {
      updateCommandForm();
    }
  }

  function updateCommandForm() {
    if (!state.currentDevice) {
      return;
    }
    const type = els.commandType.value;
    els.screenshotFields.hidden = type !== 'screenshot';
    els.rebootFields.hidden = type !== 'reboot';
    els.commandIdem.textContent = state.commandIdempotencyKey;

    const label = COMMAND_TYPE_LABELS[type] || type;
    let hint = '';
    if (state.currentDevice.status === 'retired') {
      hint = 'El dispositivo está retirado; no admite comandos.';
    } else if (!capabilitySupported(state.currentDevice.capabilities, type)) {
      hint = `El dispositivo reporta que "${label}" no está soportado.`;
    }
    els.commandSupportHint.textContent = hint;
    els.commandSupportHint.hidden = !hint;
    els.commandSubmit.disabled = state.commandSubmitting || Boolean(hint);
    els.commandSubmit.textContent = state.commandSubmitting ? 'Enviando…' : 'Enviar comando';
  }

  function metaSpan(label, ...children) {
    return h('span', {}, h('strong', {}, `${label}: `), ...children);
  }

  function resultStatusBadge(status) {
    return statusBadge(status, RESULT_STATUS_LABELS);
  }

  function auditPanel(command) {
    const entry = state.audit.get(command.id);
    if (!entry || !entry.open) {
      return null;
    }
    const panel = h('div', { class: 'audit-panel', id: `audit-${command.id}` });
    if (entry.loading) {
      panel.append(h('p', { class: 'muted' }, 'Cargando auditoría…'));
    } else if (entry.error) {
      panel.append(h('p', { class: 'error', role: 'alert' }, entry.error));
    } else if (!entry.events || entry.events.length === 0) {
      panel.append(h('p', { class: 'muted' }, 'Sin eventos de auditoría.'));
    } else {
      const list = h('ol', { class: 'audit-list' });
      for (const event of entry.events) {
        const item = h('li', {});
        item.append(h('strong', {}, event.action || 'evento'));
        const actor = event.actorType
          ? ` · ${event.actorType}${event.actorId ? `:${shortId(event.actorId, 12)}` : ''}`
          : '';
        item.append(document.createTextNode(actor));
        item.append(document.createTextNode(' · '));
        item.append(timeEl(event.createdAt));
        if (event.payload && Object.keys(event.payload).length > 0) {
          item.append(h('pre', { class: 'audit-payload' }, formatJson(event.payload)));
        }
        list.append(item);
      }
      panel.append(list);
    }
    return panel;
  }

  function renderCommandItem(command) {
    const li = h('li', { class: 'command-item' });

    const auditEntry = state.audit.get(command.id);
    const auditOpen = Boolean(auditEntry && auditEntry.open);
    const auditId = `audit-${command.id}`;

    const header = h('div', { class: 'command-header' });
    const title = h('div', { class: 'command-title' });
    title.append(
      document.createTextNode(COMMAND_TYPE_LABELS[command.type] || command.type || 'Comando'),
      statusBadge(command.status, COMMAND_STATUS_LABELS),
      h('code', { title: command.id }, shortId(command.id, 10)),
    );
    header.append(title);

    const actions = h('div', { class: 'command-actions' });
    const auditButton = h(
      'button',
      {
        class: 'btn btn-secondary btn-small',
        type: 'button',
        'aria-expanded': auditOpen ? 'true' : 'false',
        'aria-controls': auditId,
        'data-audit-for': command.id,
      },
      auditOpen ? 'Ocultar auditoría' : 'Ver auditoría',
    );
    auditButton.addEventListener('click', () => toggleAudit(command.id));
    actions.append(auditButton);

    if (hasPerm('commands:write') && !TERMINAL_COMMAND_STATUSES.has(command.status)) {
      const cancelButton = h(
        'button',
        {
          class: 'btn btn-secondary btn-small',
          type: 'button',
          'data-cancel-for': command.id,
        },
        'Cancelar',
      );
      cancelButton.addEventListener('click', () => cancelCommand(command.id, cancelButton));
      actions.append(cancelButton);
    }
    header.append(actions);
    li.append(header);

    const target = Array.isArray(command.targets)
      ? command.targets.find((t) => t.deviceId === state.currentDeviceId)
      : null;
    const meta = h('div', { class: 'command-meta' });
    meta.append(
      metaSpan('Creado', timeEl(command.createdAt)),
      metaSpan('Emitido', timeEl(command.issuedAt)),
      metaSpan('Expira', timeEl(command.expiresAt)),
      metaSpan('Intentos', target ? String(target.attempts) : '—'),
      metaSpan('Estado objetivo', target ? target.status : '—'),
    );
    if (command.idempotencyKey) {
      meta.append(metaSpan('Idempotencia', h('code', {}, command.idempotencyKey)));
    }
    if (command.keyId || command.signature) {
      meta.append(metaSpan(
        'Firma',
        `${command.keyId || 'sin keyId'} · ${shortId(command.signature || '', 12)}`,
      ));
    }
    li.append(meta);

    if (command.payload && typeof command.payload === 'object' && Object.keys(command.payload).length > 0) {
      li.append(
        h('div', { class: 'result-block' }, h('div', { class: 'result-title' }, 'Payload')),
        h('pre', {}, formatJson(command.payload)),
      );
    }

    const results = Array.isArray(command.results) ? command.results : [];
    if (results.length === 0) {
      li.append(h('div', { class: 'result-block muted' }, 'Sin resultado reportado todavía.'));
    } else {
      for (const result of results) {
        const block = h('div', { class: 'result-block' });
        const titleRow = h(
          'div',
          { class: 'result-title' },
          'Resultado',
          resultStatusBadge(result.status),
          result.finishedAt ? h('span', { class: 'muted' }, `· ${formatDateTime(result.finishedAt)}`) : null,
        );
        block.append(titleRow);
        const details = [];
        if (result.exitCode !== undefined && result.exitCode !== null) {
          details.push(`Código de salida: ${result.exitCode}`);
        }
        if (result.startedAt) {
          details.push(`Inicio: ${formatDateTime(result.startedAt)}`);
        }
        if (result.finishedAt) {
          details.push(`Fin: ${formatDateTime(result.finishedAt)}`);
        }
        if (details.length > 0) {
          block.append(h('div', { class: 'muted' }, details.join(' · ')));
        }
        let parsedOutput = null;
        if (result.outputText) {
          let output = result.outputText;
          try {
            parsedOutput = JSON.parse(output);
            output = JSON.stringify(parsedOutput, null, 2);
          } catch (_) {
            // Keep plain-text output as reported by the agent.
          }
          block.append(
            h('div', { class: 'output-text' }, h('strong', {}, 'Salida:')),
            h('pre', {}, truncateText(output, 4000)),
          );
        }
        const screenshotId = result.status === 'SUCCEEDED' ? extractScreenshotId(parsedOutput) : '';
        if (screenshotId) {
          const shotContainer = h('div', { class: 'screenshot-block', 'data-screenshot-for': screenshotId });
          block.append(shotContainer);
          renderScreenshot(shotContainer, screenshotId);
        }
        if (result.errorText) {
          block.append(
            h('div', { class: 'output-text' }, h('strong', {}, 'Error:')),
            h('pre', { class: 'error-output' }, truncateText(result.errorText, 2000)),
          );
        }
        li.append(block);
      }
    }

    const panel = auditPanel(command);
    if (panel) {
      li.append(panel);
    }
    return li;
  }

  function renderCommands() {
    if (!state.currentDevice) {
      els.commandsCard.hidden = true;
      return;
    }
    const canRead = hasPerm('commands:read');
    els.commandsCard.hidden = !canRead;
    if (!canRead) {
      return;
    }
    els.commandReadOnly.hidden = hasPerm('commands:write');
    clearNode(els.commandList);
    if (!state.commands.length) {
      els.noCommands.hidden = false;
      return;
    }
    els.noCommands.hidden = true;
    for (const command of state.commands) {
      els.commandList.append(renderCommandItem(command));
    }
  }

  function refocusCommand(selector) {
    const target = els.commandList.querySelector(selector);
    if (target) {
      focusElement(target);
    }
  }

  async function toggleAudit(commandId) {
    const current = state.audit.get(commandId);
    if (current && current.open) {
      current.open = false;
      renderCommands();
      refocusCommand(`[data-audit-for="${commandId}"]`);
      return;
    }
    const entry = current || {
      open: true,
      loading: false,
      loaded: false,
      error: '',
      events: [],
    };
    entry.open = true;
    state.audit.set(commandId, entry);

    if (entry.loaded && !entry.error) {
      renderCommands();
      refocusCommand(`[data-audit-for="${commandId}"]`);
      return;
    }

    entry.loading = true;
    entry.error = '';
    renderCommands();
    refocusCommand(`[data-audit-for="${commandId}"]`);
    try {
      const data = await api(`/v1/commands/${encodeURIComponent(commandId)}/audit`);
      entry.events = Array.isArray(data && data.events) ? data.events : [];
      entry.loading = false;
      entry.loaded = true;
      entry.error = '';
    } catch (err) {
      entry.loading = false;
      entry.error = friendlyError(err);
    }
    state.audit.set(commandId, entry);
    if (state.currentDeviceId && state.audit.get(commandId) === entry) {
      renderCommands();
      refocusCommand(`[data-audit-for="${commandId}"]`);
    }
  }

  async function cancelCommand(commandId, button) {
    const confirmed = window.confirm(
      '¿Cancelar este comando? Si el agente ya lo está ejecutando, el efecto podría completarse.',
    );
    if (!confirmed) {
      return;
    }
    if (button) {
      button.disabled = true;
      button.textContent = 'Cancelando…';
    }
    hideInlineError(els.commandsError);
    try {
      await api(`/v1/commands/${encodeURIComponent(commandId)}/cancel`, { method: 'POST' });
      flash(`Comando cancelado: ${shortId(commandId)}`, 'success');
    } catch (err) {
      showInlineError(els.commandsError, friendlyError(err));
    } finally {
      await loadCommands({ manual: true });
    }
  }

  async function submitCommand(event) {
    event.preventDefault();
    const device = state.currentDevice;
    if (!device) {
      return;
    }
    hideInlineError(els.commandFormError);
    const type = els.commandType.value;
    const label = COMMAND_TYPE_LABELS[type] || type;
    if (device.status === 'retired') {
      showInlineError(els.commandFormError, 'El dispositivo está retirado; no admite comandos.');
      return;
    }
    if (!capabilitySupported(device.capabilities, type)) {
      showInlineError(els.commandFormError, `El dispositivo reporta que "${label}" no está soportado.`);
      return;
    }

    let payload;
    if (type === 'screenshot') {
      payload = { format: 'png' };
    } else {
      const rawDelay = els.rebootDelay.value.trim();
      const delay = rawDelay === '' ? 0 : Number(rawDelay);
      if (!Number.isInteger(delay) || delay < 0 || delay > 3600) {
        showInlineError(els.commandFormError, 'El retraso debe ser un entero entre 0 y 3600 segundos.');
        focusElement(els.rebootDelay);
        return;
      }
      const reason = els.rebootReason.value.trim();
      if (reason.length > 200) {
        showInlineError(els.commandFormError, 'El motivo debe tener como máximo 200 caracteres.');
        focusElement(els.rebootReason);
        return;
      }
      payload = { delaySeconds: delay };
      if (reason) {
        payload.reason = reason;
      }
    }

    const rawTtl = els.commandTtl.value.trim();
    const ttl = rawTtl === '' ? 300 : Number(rawTtl);
    if (!Number.isInteger(ttl) || ttl < 1 || ttl > 3600) {
      showInlineError(els.commandFormError, 'El TTL debe ser un entero entre 1 y 3600 segundos.');
      focusElement(els.commandTtl);
      return;
    }

    if (type === 'reboot') {
      const delay = payload.delaySeconds;
      const confirmed = window.confirm(
        `¿Confirmas enviar el comando de reinicio a "${device.name || 'el dispositivo'}"? Retraso: ${delay} s.`,
      );
      if (!confirmed) {
        return;
      }
    }

    state.commandSubmitting = true;
    updateCommandForm();
    try {
      const data = await api('/v1/commands', {
        method: 'POST',
        body: {
          type,
          deviceId: device.id,
          payload,
          ttlSeconds: ttl,
          idempotencyKey: state.commandIdempotencyKey,
        },
      });
      const command = data && data.command ? data.command : null;
      const duplicate = Boolean(data && data.duplicate);
      if (duplicate) {
        flash(`El comando ya existía (idempotencia): ${shortId(command && command.id ? command.id : '')}`, 'success');
      } else {
        flash(`Comando enviado: ${shortId(command && command.id ? command.id : '')}`, 'success');
      }
      state.commandIdempotencyKey = newUuid();
      els.commandIdem.textContent = state.commandIdempotencyKey;
      if (type === 'reboot') {
        els.rebootDelay.value = '0';
        els.rebootReason.value = '';
      }
      await loadCommands({ manual: true });
    } catch (err) {
      showInlineError(els.commandFormError, friendlyError(err));
    } finally {
      state.commandSubmitting = false;
      updateCommandForm();
    }
  }

  function startPolling() {
    stopPolling();
    state.pollTimer = window.setInterval(pollTick, POLL_MS);
  }

  function stopPolling() {
    if (state.pollTimer) {
      clearInterval(state.pollTimer);
      state.pollTimer = null;
    }
  }

  function pollTick() {
    if (!state.me || document.visibilityState === 'hidden') {
      return;
    }
    const active = document.activeElement;
    if (state.currentDeviceId) {
      if (active && (els.commandList.contains(active) || els.commandForm.contains(active))) {
        return;
      }
      loadDetail({ silent: true });
      return;
    }
    if (!els.listView.hidden) {
      if (active && els.filters.contains(active)) {
        return;
      }
      loadDevices({ silent: true });
    }
  }

  async function bootstrap() {
    if (!state.token) {
      showLogin();
      return;
    }
    try {
      const me = await api('/v1/auth/me');
      await startSession(me);
    } catch (err) {
      if (err && err.status === 401) {
        return;
      }
      clearSession();
      showLogin(friendlyError(err));
    }
  }

  function init() {
    cacheElements();
    bindEvents();
    bootstrap();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
