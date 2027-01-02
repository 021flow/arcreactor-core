// Keep form tests independent of the cost of a full-width software WebGL frame.
// The visual suite sets its own explicit 280px and 240px sizes and quality.
export async function previewPage(browser, options = {}) {
  const page = await browser.newPage({reducedMotion:'reduce',...options});
  page.setDefaultNavigationTimeout(120000);
  page.setDefaultTimeout(45000);
  await page.addInitScript(() => {
    document.addEventListener('readystatechange', () => {
      if (document.readyState !== 'interactive') return;
      const style = document.createElement('style');
      style.textContent = 'figure arc-reactor{width:144px;height:144px}';
      document.head.append(style);
    });
  });
  return page;
}
