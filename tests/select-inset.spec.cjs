const {test, expect} = require('@playwright/test');
for(const width of [1440,390]) test(`filter arrows have their own inset at ${width}px`, async({page})=>{
 await page.setViewportSize({width,height:900});
 await page.route('**/api/state',r=>r.fulfill({json:{loaded:true,stock:{},requests:[{id:'R1',priority:1,status:'reserved',items:{ONT:1},deficit:{}}]}}));
 await page.goto('/');
 for(const id of ['status-filter','material-filter']){
  const select=page.locator('#'+id);
  await expect(select).toHaveCSS('appearance','none');
  await expect(select).toHaveCSS('background-position-x','calc(100% - 14px)');
  await expect(select).toHaveCSS('padding-right','44px');
 }
 await page.locator('#status-filter').selectOption('waiting');
 await expect(page.locator('.request-empty')).toBeVisible();
});
