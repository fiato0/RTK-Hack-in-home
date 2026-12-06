const {test, expect} = require('@playwright/test');
async function open(page) {
  await page.route('**/api/state',r=>r.fulfill({json:{loaded:true,stock:{},requests:[1,2,3].map(n=>({id:'R'+n,priority:n,status:'reserved',items:{ONT:n},deficit:{}}))}}));
  await page.goto('/');
  await expect(page.locator('.request-row')).toHaveCount(3);
}
test('selection slides between persistent request rows and keeps keyboard focus', async({page})=>{
  await page.emulateMedia({reducedMotion:'no-preference'});
  await open(page);
  await page.evaluate(()=>window.firstRow=document.querySelector('.request-row'));
  const marker=page.locator('.request-selection');
  await expect(marker).toBeVisible();
  await expect(marker).toHaveCSS('transition-duration','0.32s, 0.32s');
  const row=page.locator('.request-row').nth(2);
  await row.click();
  expect(await page.evaluate(()=>window.firstRow===document.querySelector('.request-row'))).toBe(true);
  await expect(page.locator('#request-details-body h3')).toHaveText('R3');
  await expect.poll(()=>marker.evaluate(el=>el.getAnimations().length)).toBeGreaterThan(0);
  await expect.poll(async()=>{const a=await marker.boundingBox(),b=await row.boundingBox();return Math.abs(a.y-b.y)}).toBeLessThan(1);
  await page.locator('.request-row').nth(1).focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('.request-row').nth(1)).toBeFocused();
  await expect(page.locator('#request-details-body h3')).toHaveText('R2');
});
test('selection is removed for empty results and restored after reset', async({page})=>{
  await open(page);
  await page.locator('#status-filter').selectOption('waiting');
  await expect(page.locator('.request-selection')).toBeHidden();
  await page.locator('#reset-filters').click();
  await expect(page.locator('.request-selection')).toBeVisible();
  await page.setViewportSize({width:390,height:844});
  const marker=page.locator('.request-selection');
  const active=page.locator('.request-row.is-selected');
  await expect.poll(async()=>{const a=await marker.boundingBox(),b=await active.boundingBox();return Math.abs(a.y-b.y)}).toBeLessThan(1);
});
test('reduced motion turns off the sliding request highlight', async({page})=>{
  await page.emulateMedia({reducedMotion:'reduce'});
  await open(page);
  await page.locator('.request-row').nth(2).click();
  await expect(page.locator('.request-selection')).toHaveCSS('transition-property','none');
  await expect(page.locator('#request-details-body h3')).toHaveText('R3');
});
