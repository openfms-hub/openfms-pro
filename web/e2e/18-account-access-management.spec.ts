import { expect,test } from '@playwright/test'
import { loginAs, projectVersion } from './helpers'

test.describe.serial('Account access management',()=>{
  test('admin completes account role scope and token lifecycle',async({page})=>{
    test.setTimeout(90_000)
    await loginAs(page,'admin')
    await expect(page.locator('.sidebar-subtitle')).toContainText(projectVersion)
    const adminToken=await page.evaluate(()=>localStorage.getItem('access_token'))
    expect(adminToken).toBeTruthy()
    const adminHeaders={Authorization:`Bearer ${adminToken}`}
    const suffix=Date.now().toString();const roleCode=`e2e_viewer_${suffix}`;const username=`e2e_account_${suffix}`;const originalPassword='E2ePassword123!';const newPassword='E2ePassword456!'
    const request=page.request

    await page.goto('/accounts');await expect(page.locator('h2')).toContainText(/账号管理|Account Management/);await expect(page.locator('.resource-table')).toBeVisible()
    await page.goto('/roles');await expect(page.locator('h2')).toContainText(/角色与权限|Roles & Permissions/);await expect(page.locator('.resource-table')).toBeVisible()

    const permissionsResponse=await request.get('/api/permissions',{headers:adminHeaders});expect(permissionsResponse.ok()).toBeTruthy();const permissions=(await permissionsResponse.json()).data.items as any[]
    const permissionIDs=permissions.filter(permission=>['organization:read','vehicle:read'].includes(permission.code)).map(permission=>permission.id);expect(permissionIDs.length).toBe(2)
    const roleResponse=await request.post('/api/roles',{headers:adminHeaders,data:{code:roleCode,name:`E2E Viewer ${suffix}`,description:'E2E scoped read role'}});expect(roleResponse.status()).toBe(201);const role=(await roleResponse.json()).data
    const replacePermissions=await request.put(`/api/roles/${role.id}/permissions`,{headers:adminHeaders,data:{permission_ids:permissionIDs}});expect(replacePermissions.ok()).toBeTruthy()

    const accountResponse=await request.post('/api/accounts',{headers:adminHeaders,data:{username,password:originalPassword,display_name:`E2E Account ${suffix}`,email:`${username}@openfms.local`,locale:'zh-CN',timezone:'Asia/Shanghai'}});expect(accountResponse.status()).toBe(201);const account=(await accountResponse.json()).data
    const scopeResponse=await request.get('/api/organization-scope',{headers:adminHeaders});const organizations=(await scopeResponse.json()).data.organizations as any[];const shanghai=organizations.find(org=>org.code==='FLEET-SH')||organizations.find(org=>org.type==='fleet');expect(shanghai).toBeTruthy()
    const bindingResponse=await request.put(`/api/accounts/${account.id}/role-bindings`,{headers:adminHeaders,data:{bindings:[{role_id:role.id,scope_type:'organization',scope_id:shanghai.id}]}});expect(bindingResponse.ok()).toBeTruthy()

    const login=async(password:string)=>{const response=await request.post('/api/auth/login',{data:{username,password}});return {response,body:await response.json()}}
    const firstLogin=await login(originalPassword);expect(firstLogin.response.ok()).toBeTruthy();const firstToken=firstLogin.body.data.access_token as string
    const scopedOrganizations=await request.get('/api/organizations?page=1&page_size=100',{headers:{Authorization:`Bearer ${firstToken}`}});expect(scopedOrganizations.ok()).toBeTruthy();const scopedItems=(await scopedOrganizations.json()).data.items as any[];expect(scopedItems.some(org=>org.id===shanghai.id)).toBeTruthy();expect(scopedItems.every(org=>org.path.startsWith(shanghai.path))).toBeTruthy()

    expect((await request.delete(`/api/accounts/${account.id}`,{headers:adminHeaders})).status()).toBe(204)
    expect((await request.get('/api/organizations',{headers:{Authorization:`Bearer ${firstToken}`}})).status()).toBe(401)
    expect((await login(originalPassword)).response.status()).toBe(401)
    expect((await request.post(`/api/accounts/${account.id}/enable`,{headers:adminHeaders})).status()).toBe(204)
    expect((await request.get('/api/organizations',{headers:{Authorization:`Bearer ${firstToken}`}})).status()).toBe(401)
    const enabledLogin=await login(originalPassword);expect(enabledLogin.response.ok()).toBeTruthy();const enabledToken=enabledLogin.body.data.access_token as string
    expect((await request.post(`/api/accounts/${account.id}/reset-password`,{headers:adminHeaders,data:{new_password:newPassword}})).status()).toBe(204)
    expect((await request.get('/api/organizations',{headers:{Authorization:`Bearer ${enabledToken}`}})).status()).toBe(401)
    expect((await login(originalPassword)).response.status()).toBe(401);expect((await login(newPassword)).response.ok()).toBeTruthy()

    const accountsList=await request.get('/api/accounts?page=1&page_size=100',{headers:adminHeaders});const admin=(await accountsList.json()).data.items.find((item:any)=>item.username==='admin');expect((await request.delete(`/api/accounts/${admin.id}`,{headers:adminHeaders})).status()).toBe(403)
    const rolesList=await request.get('/api/roles?page=1&page_size=100',{headers:adminHeaders});const systemAdmin=(await rolesList.json()).data.items.find((item:any)=>item.code==='admin');expect((await request.put(`/api/roles/${systemAdmin.id}`,{headers:adminHeaders,data:{name:'Changed',description:''}})).status()).toBe(403)
    expect((await request.delete(`/api/roles/${role.id}`,{headers:adminHeaders})).status()).toBe(409)

    expect((await request.put(`/api/accounts/${account.id}/role-bindings`,{headers:adminHeaders,data:{bindings:[]}})).ok()).toBeTruthy()
    expect((await request.delete(`/api/roles/${role.id}`,{headers:adminHeaders})).status()).toBe(204)
    expect((await request.delete(`/api/accounts/${account.id}`,{headers:adminHeaders})).status()).toBe(204)
  })
})
