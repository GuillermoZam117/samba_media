#!/usr/bin/env node
'use strict';

// Smoke opcional de la consola admin embebida (US-009) con navegador real.
// Requiere: API local levantada (p. ej. `make api`), Node.js, Playwright y Chrome/Chromium.
// Uso: NODE_PATH=/ruta/a/node_modules UI_BASE=http://127.0.0.1:18081 node scripts/ui-smoke.cjs
// Variables opcionales: UI_CHROME (ruta al binario), SEED_PASSWORD, UI_SCREENSHOT.

const path = require('path');
const os = require('os');
const { chromium } = require('playwright');

(async () => {
  const base = process.env.UI_BASE || 'http://127.0.0.1:18081';
  const chrome = process.env.UI_CHROME || '/usr/bin/google-chrome';
  const password = process.env.SEED_PASSWORD || 'DemoPass123!';
  const screenshotPath = process.env.UI_SCREENSHOT || path.join(os.tmpdir(), 'admin-ui-smoke.png');
  const browser = await chromium.launch({ headless: true, executablePath: chrome });
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (err) => errors.push('pageerror: ' + err.message));
  page.on('console', (msg) => { if (msg.type() === 'error') errors.push('console: ' + msg.text()); });
  page.on('requestfailed', (req) => errors.push('requestfailed: ' + req.url() + ' ' + (req.failure()?.errorText || '')));
  let pass = 0, fail = 0;
  const ok = (m) => { pass++; console.log('PASS', m); };
  const ko = (m, d) => { fail++; console.error('FAIL', m, d || ''); };
  const check = (cond, m, d) => cond ? ok(m) : ko(m, d);

  await page.goto(base + '/admin/', { waitUntil: 'networkidle' });
  check((await page.title()).includes('Samba Media'), 'panel carga con título');
  check(await page.locator('#login-view').isVisible(), 'login view visible');
  check(await page.locator('label[for="login-email"]').count() === 1, 'label email');
  check(await page.locator('label[for="login-password"]').count() === 1, 'label password');

  // Credenciales inválidas
  await page.fill('#login-email', 'operator-a@samba.test');
  await page.fill('#login-password', 'incorrecta');
  await page.click('#login-submit');
  await page.waitForFunction(() => !document.getElementById('login-error').hidden && document.getElementById('login-error').textContent.length > 0);
  check((await page.textContent('#login-error')).includes('incorrectos'), 'error credenciales inválidas');

  // MFA challenge admin-a y cancelar
  await page.fill('#login-email', 'admin-a@samba.test');
  await page.fill('#login-password', password);
  await page.click('#login-submit');
  await page.waitForFunction(() => !document.getElementById('mfa-form').hidden);
  check(await page.locator('#mfa-form').isVisible(), 'MFA form aparece para admin');
  check(await page.locator('#login-form').isHidden(), 'login form oculto en MFA');
  await page.click('#mfa-cancel');
  check(await page.locator('#login-form').isVisible(), 'cancelar MFA vuelve a login');

  // Login operador
  await page.fill('#login-email', 'operator-a@samba.test');
  await page.fill('#login-password', password);
  await page.click('#login-submit');
  await page.waitForSelector('#list-view:not([hidden])');
  await page.waitForFunction(() => document.querySelectorAll('#device-rows tr').length > 0);
  check(await page.locator('#session-user').textContent() === 'operator-a@samba.test', 'usuario en topbar');
  check((await page.locator('#session-role').textContent()) === 'operator', 'rol en topbar');
  check((await page.locator('#device-rows tr').count()) > 0, 'lista dispositivos con filas');
  const summary = await page.textContent('#list-summary');
  check(/Mostrando/.test(summary), 'resumen de paginación', summary);

  // Filtros
  await page.selectOption('#filter-status', 'offline');
  await page.click('#filter-apply');
  await page.waitForTimeout(400);
  const offlineSummary = await page.textContent('#list-summary');
  check(/Mostrando \d+–\d+ de \d+ dispositivo/.test(offlineSummary), 'filtro estado responde', offlineSummary);
  await page.click('#filter-clear');
  await page.waitForFunction(() => document.querySelectorAll('#device-rows tr').length > 0);
  // búsqueda client-side que no coincide
  await page.fill('#filter-search', 'zzz-no-existe-zzz');
  await page.waitForFunction(() => !document.getElementById('device-empty').hidden);
  check((await page.textContent('#device-empty')).includes('Ningún dispositivo'), 'búsqueda sin coincidencias muestra vacío');
  await page.fill('#filter-search', '');
  await page.waitForFunction(() => !document.getElementById('device-table-wrap').hidden && document.querySelectorAll('#device-rows tr').length > 0);

  // Abrir detalle del primer dispositivo
  await page.locator('#device-rows .device-link').first().click();
  await page.waitForSelector('#detail-view:not([hidden])');
  await page.waitForFunction(() => document.querySelectorAll('#device-meta dt').length >= 8);
  check(await page.locator('#detail-title').isVisible(), 'detalle visible');
  const meta = await page.textContent('#device-meta');
  check(meta.includes('Último heartbeat') && meta.includes('Sistema operativo'), 'detalle muestra metadata', meta.slice(0, 200));
  check(await page.locator('#command-card').isVisible(), 'consola comando visible para operator');
  check(await page.locator('#commands-card').isVisible(), 'comandos recientes visibles');
  check((await page.textContent('#command-idem')).length >= 30, 'idempotencyKey generada visible');

  // Cambiar tipo a reboot muestra opciones; volver a screenshot
  await page.selectOption('#command-type', 'reboot');
  check(await page.locator('#reboot-fields').isVisible(), 'campos reboot visibles');
  await page.selectOption('#command-type', 'screenshot');
  check(await page.locator('#screenshot-fields').isVisible(), 'campos screenshot visibles');

  // Enviar screenshot (dispositivo sin agente quedará QUEUED)
  await page.fill('#command-ttl', '60');
  await page.click('#command-submit');
  await page.waitForFunction(() => document.querySelectorAll('#command-list .command-item').length > 0);
  await page.waitForFunction(() => document.getElementById('flash').textContent.includes('Comando enviado'));
  check((await page.textContent('#flash')).includes('Comando enviado'), 'flash comando enviado');
  const firstItem = page.locator('#command-list .command-item').first();
  check((await firstItem.textContent()).includes('Captura de pantalla'), 'comando aparece en lista');
  check(await firstItem.locator('[data-audit-for]').count() === 1, 'botón auditoría presente');
  const idemAfter = await page.textContent('#command-idem');
  check(idemAfter.length >= 30, 'idempotencyKey renovada');

  // Auditoría
  await firstItem.locator('[data-audit-for]').click();
  await page.waitForFunction(() => document.querySelectorAll('.audit-list li').length >= 4);
  const auditText = await page.locator('.audit-list').textContent();
  check(auditText.includes('command.created') && auditText.includes('command.queued'), 'auditoría carga eventos', auditText.slice(0, 200));
  check(await firstItem.locator('[data-audit-for]').getAttribute('aria-expanded') === 'true', 'aria-expanded auditoría true');

  // Cancelar comando
  page.once('dialog', (d) => d.accept());
  await firstItem.locator('[data-cancel-for]').click();
  await page.waitForFunction(() => document.getElementById('flash').textContent.includes('Comando cancelado'));
  await page.waitForFunction(() => {
    const items = document.querySelectorAll('#command-list .command-item');
    return items.length > 0 && items[0].textContent.includes('Cancelado');
  });
  check((await page.locator('#command-list .command-item').first().textContent()).includes('Cancelado'), 'comando cancelado visible');
  check(await page.locator('#command-list .command-item').first().locator('[data-cancel-for]').count() === 0, 'sin botón cancelar en estado terminal');

  // Recarga conserva ruta y sesión (sessionStorage)
  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForSelector('#detail-view:not([hidden])');
  await page.waitForFunction(() => document.querySelectorAll('#command-list .command-item').length > 0);
  check(await page.locator('#detail-view').isVisible(), 'reload conserva sesión y detalle');
  check((await page.textContent('#detail-subtitle')).startsWith('ID '), 'subtítulo detalle tras reload');

  // Volver a lista
  await page.click('#back-to-list');
  await page.waitForSelector('#list-view:not([hidden])');
  await page.waitForFunction(() => document.querySelectorAll('#device-rows tr').length > 0);
  check(await page.locator('#list-view').isVisible(), 'volver a lista funciona');

  // Logout
  await page.click('#logout-btn');
  await page.waitForSelector('#login-view:not([hidden])');
  check(await page.locator('#login-form').isVisible(), 'logout vuelve a login');
  check(await page.evaluate(() => sessionStorage.length === 0), 'sessionStorage limpio tras logout');

  await page.screenshot({ path: screenshotPath, fullPage: true });
  const unexpected = errors.filter((e) => !e.includes('401') && !e.includes('Unauthorized'));
  check(unexpected.length === 0, 'sin errores JS/CSP/red', unexpected.join(' | '));

  await browser.close();
  console.log(`==> UI smoke: PASS=${pass} FAIL=${fail}`);
  process.exit(fail === 0 ? 0 : 1);
})().catch((err) => { console.error(err); process.exit(1); });
