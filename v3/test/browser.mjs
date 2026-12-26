import assert from 'node:assert/strict';
import { chromium, firefox, webkit } from 'playwright';

const [mode] = process.argv.slice(2);
const base = 'http://127.0.0.1:3000';
const mobile = mode === 'mobile' || mode === 'touch-resize';
const viewport = mobile ? { width: 390, height: 844 } : { width: 1280, height: 800 };
const pixel = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jRZkAAAAASUVORK5CYII=',
  'base64',
);

async function run(engine) {
  const browser = await engine.launch();
  try {
    const page = await browser.newPage({ viewport, isMobile: mobile, hasTouch: mobile });
    const errors = [];
    page.setDefaultTimeout(6000);
    page.on('pageerror', (error) => errors.push(error.message));
    await page.goto(base);
    const home = page.getByRole('main', { name: 'Dashboard' });
    await home.waitFor();
    const button = (name) => page.getByRole('button', { name, exact: true });
    const click = (locator) => mobile ? locator.tap() : locator.click();
    const activate = (name) => click(button(name));
    const controls = button('Dashboard controls');
    await controls.waitFor();
    const fromMenu = async (name) => {
      await activate('Dashboard controls');
      await activate(name);
    };
    const cleanHome = async () => {
      await controls.waitFor();
      assert.equal(await controls.getAttribute('aria-expanded'), 'false');
      assert.equal(await page.getByRole('banner').count(), 0);
      assert.equal(await page.getByRole('searchbox').count(), 0);
      assert.equal(await button('Edit dashboard').count(), 0);
      assert.equal(await button('Customize').count(), 0);
      assert.equal(await page.locator('.card-tools').count(), 0);
    };
    await cleanHome();
    const submit = async () => {
      await click(page.locator('dialog button[type=submit]'));
      await page.getByRole('dialog').waitFor({ state: 'hidden' });
    };
    const add = async (name) => {
      await activate('Add service');
      await page.getByLabel('Name', { exact: true }).fill(name);
      await page.getByLabel('Service address').fill(name.toLowerCase() + '.example.test:8096');
      await submit();
      await page.getByRole('article', { name }).waitFor();
    };
    const editFromCard = async (name) => {
      const card = page.getByRole('article', { name, exact: true });
      assert.equal(await card.locator('a[href]').count(), 0);
      const before = page.url();
      await click(card.getByText(name, { exact: true }));
      await page.getByRole('dialog', { name: 'Edit service' }).waitFor();
      assert.equal(await page.getByLabel('Name', { exact: true }).inputValue(), name);
      assert.equal(page.url(), before);
      assert.equal(page.context().pages().length, 1);
    };
    const savedTiles = async () => {
      const { config } = await (await page.request.get(base + '/api/dashboard')).json();
      return config.layout.grid;
    };
    const saved = async (check) => {
      await page.waitForFunction(async (expected) => {
        const { config } = await (await fetch('/api/dashboard')).json();
        if (expected === 'drag') return config.layout.grid[0].y === 2 && config.layout.grid[0].w === 4;
        return config.view.mode === expected;
      }, check);
    };

    const checkAnimation = async (effect, expectedMotion = true) => {
      const canvas = page.locator('canvas.' + effect);
      await canvas.waitFor();
      const moving = await canvas.evaluate(async (node) => {
        const frame = () => new Promise((resolve) => requestAnimationFrame(resolve));
        await frame();
        await frame();
        const initial = node.toDataURL();
        for (let i = 0; i < 5; i++) await frame();
        return node.toDataURL() !== initial;
      });
      assert.equal(moving, expectedMotion, effect + ' motion state');
    };

    if (mode === 'invalid') {
      assert.match(await page.getByRole('alert').textContent(), /locked/);
      await activate('Dashboard controls');
      assert.equal(await button('Edit dashboard').count(), 0);
      assert.equal(await button('Customize').count(), 0);
    } else if (mode === 'desktop') {
      await controls.hover();
      await button('Edit dashboard').waitFor();
      await page.keyboard.press('Escape');
      await cleanHome();
      await fromMenu('Edit dashboard');
      await page.getByLabel('Admin password').fill(process.env.TEST_ADMIN_PASSWORD);
      await submit();
      await add('Library');
      await add('Photos');
      const corner = button('Position and size Library');
      const column = await page.locator('.board').evaluate((node) =>
        (node.clientWidth + parseFloat(getComputedStyle(node).columnGap)) / 10);
      const dragCorner = async (columns) => {
        const rect = await corner.boundingBox();
        assert.ok(rect);
        const x = rect.x + rect.width / 2;
        const y = rect.y + rect.height / 2;
        await page.mouse.move(x, y);
        await page.mouse.down();
        await page.mouse.move(x + columns * column, y, { steps: 10 });
        await page.locator('.size-label').waitFor();
      };
      await dragCorner(1);
      await page.getByText('24 × 8', { exact: true }).waitFor();
      await page.keyboard.press('Escape');
      await page.mouse.up();
      await page.locator('.size-label').waitFor({ state: 'hidden' });
      assert.equal(await page.getByRole('dialog').count(), 0);
      await dragCorner(1);
      await page.mouse.up();
      await page.waitForFunction(async () => {
        const { config } = await (await fetch('/api/dashboard')).json();
        return config.layout.grid[0].w === 6 && config.layout.grid[1].y === 2;
      });
      await page.reload();
      await corner.waitFor();
      await dragCorner(-2);
      await page.mouse.up();
      await page.waitForFunction(async () => {
        const { config } = await (await fetch('/api/dashboard')).json();
        return config.layout.grid[0].w === 4;
      });
      assert.equal(await page.getByRole('dialog').count(), 0);
      const handle = page.locator('article[aria-label=Library] .grip');
      const box = await handle.boundingBox();
      assert.ok(box);
      const step = await page.locator('.board').evaluate((node) => {
        const css = getComputedStyle(node);
        return (parseFloat(css.gridAutoRows) + parseFloat(css.rowGap)) * 4;
      });
      const x = box.x + box.width / 2;
      const y = box.y + box.height / 2;
      await page.mouse.move(x, y);
      await page.mouse.down();
      await page.mouse.move(x, y + step * 2, { steps: 12 });
      await page.mouse.up();
      await saved('drag');
      const before = await savedTiles();
      let writes = 0;
      page.on('request', (request) => {
        if (request.method() === 'PUT' && request.url().endsWith('/api/layout')) writes++;
      });
      await activate('Arrange tiles');
      await page.getByRole('heading', { name: 'Arrange tiles' }).waitFor();
      assert.equal(await page.locator('.layout-tile').count(), 2);
      await activate('Library');
      await activate('Decrease width');
      const photos = await button('Photos').boundingBox();
      const unit = await page.locator('.layout-grid').evaluate((grid) => parseFloat(getComputedStyle(grid).gridAutoRows) * 4);
      const centerX = photos.x + photos.width / 2;
      const centerY = photos.y + photos.height / 2;
      await page.mouse.move(centerX, centerY);
      await page.mouse.down();
      await page.mouse.move(centerX, centerY - unit * 2, { steps: 10 });
      await page.mouse.up();
      await activate('Undo');
      await activate('Redo');
      assert.deepEqual(await savedTiles(), before);
      assert.equal(writes, 0);
      await activate('Save');
      await button('Done').waitFor();
      assert.equal(writes, 1);
      const after = await savedTiles();
      assert.equal(after[0].w, 3.75);
      assert.equal(after[1].y, 0);
      await activate('Arrange tiles');
      await activate('Increase height');
      await activate('Cancel');
      await button('Done').waitFor();
      assert.deepEqual(await savedTiles(), after);
      await activate('List view');
      await saved('list');
      await editFromCard('Photos');
      await page.getByLabel('Name', { exact: true }).fill('Photo archive');
      await submit();
      await activate('Scan network');
      await page.getByText('No supported services found.').waitFor();
      await page.reload();
      await page.getByRole('heading', { name: 'Edit dashboard' }).waitFor();
      assert.equal(await button('List view').getAttribute('aria-pressed'), 'true');
      await activate('Done');
      await cleanHome();
      await page.getByRole('link', { name: /Photo archive/ }).waitFor();
      await page.keyboard.press('/');
      await page.getByRole('searchbox').fill('archive');
      assert.equal(await page.getByRole('article').count(), 1);
      await page.keyboard.press('Escape');
      await cleanHome();
      await fromMenu('Customize');
      await page.getByRole('heading', { name: 'Customize' }).waitFor();
      await activateMotion(page, 'starfield');
      await page.getByLabel('Trail length').press('ArrowRight');
      await page.getByLabel('Nebula brightness').press('ArrowLeft');
      await checkAnimation('starfield');
      await page.emulateMedia({ reducedMotion: 'reduce' });
      await checkAnimation('starfield', false);
      await page.emulateMedia({ reducedMotion: 'no-preference' });
      await page.locator('select[name=effect]').selectOption('rain');
      await checkAnimation('rain');
      await page.getByLabel('Speed').press('Home');
      await checkAnimation('rain', false);
      await page.getByLabel('Speed').press('End');
      await checkAnimation('rain');
      await page.locator('select[name=effect]').selectOption('starfield');
      await checkAnimation('starfield');
      await page.goBack();
      await cleanHome();
      await fromMenu('Sign out');
      await button('Sign out').waitFor({ state: 'hidden' });
      await page.getByText('Signed out.').waitFor();
      await fromMenu('Customize');
      await page.getByLabel('Admin password').waitFor();
      await activate('Cancel');
      await cleanHome();
    } else if (mode === 'keyboard') {
      const pressButton = async (name) => {
        const locator = button(name);
        for (let i = 0; i < 40; i++) {
          await page.keyboard.press('Tab');
          if (await locator.evaluate((node) => document.activeElement === node)) {
            await page.keyboard.press('Enter');
            return;
          }
        }
        assert.fail('Keyboard could not reach ' + name);
      };
      await pressButton('Dashboard controls');
      await pressButton('Edit dashboard');
      await button('Done').waitFor();
      await pressButton('Add service');
      await page.getByRole('dialog').waitFor();
      await page.keyboard.type('Music');
      await page.keyboard.press('Tab');
      await page.keyboard.type('music.example.test');
      await page.keyboard.press('Enter');
      await button('Edit Music').waitFor();
      await pressButton('Edit Music');
      await page.getByRole('dialog').waitFor();
      await page.keyboard.press('Escape');
      await page.getByRole('dialog').waitFor({ state: 'hidden' });
      await pressButton('Add service');
      await page.getByRole('dialog').waitFor();
      await page.keyboard.type('Books');
      await page.keyboard.press('Tab');
      await page.keyboard.type('books.example.test');
      await page.keyboard.press('Enter');
      await button('Move Books earlier').waitFor();
      await pressButton('Move Books earlier');
      await page.locator('article:first-child[aria-label=Books]').waitFor();
      await pressButton('Position and size Books');
      await pressButton('Increase height');
      await pressButton('Music');
      await page.keyboard.press('Shift+ArrowLeft');
      await pressButton('Save');
      await button('Done').waitFor();
      const { config } = await (await page.request.get(base + '/api/dashboard')).json();
      assert.equal(config.layout.grid[0].h, 2.25);
      assert.equal(config.layout.grid[1].w, 4.75);
      await pressButton('Customize');
      const theme = page.getByRole('combobox', { name: 'Theme', exact: true });
      await theme.waitFor();
      assert.ok(await theme.evaluate((node) => document.activeElement === node));
      await page.keyboard.press('End');
      await pressButton('Save');
      await button('Done').waitFor();
      assert.equal(await page.locator('html').getAttribute('data-theme'), 'dark');
      await pressButton('Done');
      await cleanHome();
      assert.equal(await controls.evaluate((node) => document.activeElement === node), true);
    } else if (mode === 'touch-resize') {
      await fromMenu('Edit dashboard');
      await add('Main');
      await add('Second');
      await activate('Position and size Main');
      const session = await page.context().newCDPSession(page);
      const drag = async (locator, dx, dy) => {
        const rect = await locator.boundingBox();
        const touch = (type, step) => session.send('Input.dispatchTouchEvent', {
          type, touchPoints: type === 'touchEnd' ? [] : [{
            x: rect.x + rect.width / 2 + step * dx / 8,
            y: rect.y + rect.height / 2 + step * dy / 8,
          }],
        });
        await touch('touchStart', 0);
        for (let step = 1; step <= 8; step++) await touch('touchMove', step);
        await touch('touchEnd');
      };
      await drag(page.locator('.layout-tile.selected .miniature'), 33, 34);
      await drag(button('Second'), -33, 34);
      assert.equal((await savedTiles())[0].w, 5);
      await activate('Save');
      await button('Done').waitFor();
      await page.reload();
      const [main, neighbor] = await savedTiles();
      assert.deepEqual([main.w, main.h, neighbor.x, neighbor.y], [6, 3, 4, 4]);
    } else if (mode === 'mobile') {
      await activate('Dashboard controls');
      await button('Edit dashboard').waitFor();
      await page.touchscreen.tap(viewport.width - 12, 44);
      await cleanHome();
      await fromMenu('Edit dashboard');
      await button('Done').waitFor();
      assert.equal(await page.locator('input[type=password]').count(), 0);
      await add('Music');
      await add('Cinema');
      await editFromCard('Cinema');
      await activate('Cancel');
      await activate('Position and size Cinema');
      await button('Cinema').waitFor();
      assert.equal(await button('Cinema').getAttribute('aria-pressed'), 'true');
      assert.equal(await page.locator('.layout-tile').count(), 2);
      assert.equal(await page.getByRole('dialog').count(), 0);
      await activate('Decrease width');
      await activate('Increase height');
      await activate('Music');
      await activate('Decrease width');
      await activate('Save');
      await button('Done').waitFor();
      const [music, cinemaTile] = await savedTiles();
      assert.deepEqual([music.w, cinemaTile.w, cinemaTile.h], [4.75, 4.75, 2.25]);
      await activate('Move Cinema earlier');
      await page.locator('article:first-child[aria-label=Cinema]').waitFor();
      await activate('Done');
      await cleanHome();
      assert.equal(await page.getByRole('article').count(), 2);
      assert.equal(await page.locator('article small').count(), 0);
      const cinema = page.getByRole('link', { name: 'Cinema', exact: true });
      assert.equal(await cinema.getAttribute('href'), 'http://cinema.example.test:8096/');
      assert.equal(await cinema.getAttribute('target'), '_blank');
      await fromMenu('Arrange tiles');
      await page.getByRole('heading', { name: 'Arrange tiles' }).waitFor();
      for (const width of [320, 390, 768]) {
        await page.setViewportSize({ width, height: 780 });
        assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
      }
      await page.setViewportSize(viewport);
      await activate('Cancel');
      await cleanHome();
      await activate('Dashboard controls');
      await page.touchscreen.tap(viewport.width - 70, viewport.height / 2 + 50);
      await cleanHome();
      assert.equal(page.context().pages().length, 1);
      await fromMenu('Customize');
      await click(page.locator('summary', { hasText: /^Image$/ }));
      await page.getByLabel('Upload background').setInputFiles({ name: 'test.png', mimeType: 'image/png', buffer: pixel });
      await page.waitForFunction(() => document.querySelector('.preview > div').style.backgroundImage.includes('blob:'));
      await activate('Set color #254450');
      await activateMotion(page, 'snow');
      await checkAnimation('snow');
      await activate('Save');
      await cleanHome();
      await page.reload();
      await page.locator('article:first-child[aria-label=Cinema]').waitFor();
      const { config } = await (await page.request.get(base + '/api/dashboard')).json();
      assert.equal(config.background.color.value, '#254450');
      assert.equal(config.background.effect.type, 'snow');
      await checkAnimation('snow');
      await page.setViewportSize({ width: 1920, height: 1080 });
      await page.waitForFunction(() => {
        const canvas = document.querySelector('canvas.snow');
        return canvas.clientWidth === 1920 && canvas.width > canvas.height && canvas.width * canvas.height <= 1_442_000;
      });
      await page.setViewportSize(viewport);
      await page.waitForFunction(() => {
        const canvas = document.querySelector('canvas.snow');
        return canvas.clientWidth === 390 && canvas.width < canvas.height;
      });
      await checkAnimation('snow');
      assert.equal(config.background.image.enabled, true);
      assert.deepEqual(await (await page.request.get(base + config.background.image.path)).body(), pixel);
      await fromMenu('Search services');
      await page.getByRole('searchbox').fill('Music');
      await page.getByRole('article', { name: 'Cinema' }).waitFor({ state: 'hidden' });
      await activate('Close search');
      await cleanHome();
      await fromMenu('List view');
      await page.locator('.list article[aria-label=Music]').waitFor();
      await fromMenu('Edit dashboard');
      await activate('Unpin Cinema');
      await button('Pin Cinema').waitFor();
      await activate('Done');
      await fromMenu('Grid view');
      await cleanHome();
      await page.locator('.board article[aria-label=Music]').waitFor();
      assert.equal(await page.getByRole('article').count(), 1);
      await fromMenu('Edit dashboard');
      await button('Pin Cinema').waitFor();
      await page.getByRole('searchbox').fill('Music');
      await activate('Edit Music');
      await activate('Delete service');
      await submit();
      await activate('Clear search');
      await button('Edit Cinema').waitFor();
      await activate('Pin Cinema');
      await button('Unpin Cinema').waitFor();
      await activate('Done');
      await cleanHome();
      for (const width of [320, 375, 412, 768]) {
        await page.setViewportSize({ width, height: 780 });
        assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
      }
    } else {
      throw new Error('Unknown browser scenario');
    }
    assert.deepEqual(errors, []);
    console.log(engine.name(), browser.version(), mode, viewport.width + '×' + viewport.height, 'passed');
  } finally {
    await browser.close();
  }
}

async function activateMotion(page, type) {
  await page.getByText('Motion & overlay', { exact: true }).click();
  await page.locator('select[name=effect]').selectOption(type);
  await page.getByRole('checkbox', { name: 'Show effect' }).check();
}

const engines = { desktop: firefox, invalid: chromium, keyboard: chromium, 'touch-resize': chromium, mobile: webkit };
await run(engines[mode]);
