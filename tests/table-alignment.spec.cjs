const {test, expect} = require('@playwright/test');
const demo = require('../testdata/demo.json');
for (const width of [1440, 1000, 390]) test(`request columns stay aligned while filtering at ${width}px`, async ({page}) => {
  await page.setViewportSize({width,height:950});
  await page.route('**/api/state', r => r.fulfill({json:{loaded:true,stock:{},requests:demo.requests.map((r,i)=>({...r,status:i ? 'reserved':'waiting'}))}}));
  await page.goto('/');
  await expect(page.locator('.request-row')).toHaveCount(4);
  await page.evaluate(()=>document.fonts.ready);
  const columns = () => page.locator('.requests th').evaluateAll(nodes=>nodes.map(el=>{const b=el.getBoundingClientRect();return {x:b.x,width:b.width};}));
  const original = await columns();
  // Text inside each header and cell must share its left edge.
  const offsets = await page.locator('.request-row').first().evaluate(row=>[...row.cells].map((td,i)=>{
    const th=row.closest('table').querySelectorAll('th')[i];
    return Math.abs((td.getBoundingClientRect().x + parseFloat(getComputedStyle(td).paddingLeft))-(th.getBoundingClientRect().x + parseFloat(getComputedStyle(th).paddingLeft)));
  }));
  for(const delta of offsets) expect(delta).toBeLessThan(1);
  for (const filter of ['waiting','cancelled','']) {
    await page.locator('#status-filter').selectOption(filter);
    const current = await columns();
    for(let i=0;i<4;i++) {
      expect(Math.abs(current[i].x-original[i].x)).toBeLessThan(1);
      expect(Math.abs(current[i].width-original[i].width)).toBeLessThan(1);
    }
  }
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
});
