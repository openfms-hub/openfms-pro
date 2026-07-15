import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client',()=>({getOrganizationScope:vi.fn(),getAccountsPage:vi.fn(),getAccount:vi.fn(),getAccountRoleBindings:vi.fn(),getRolesPage:vi.fn(),createAccount:vi.fn(),updateAccount:vi.fn(),disableAccount:vi.fn(),enableAccount:vi.fn(),resetAccountPassword:vi.fn(),replaceAccountRoleBindings:vi.fn()}))
vi.mock('react-i18next',()=>({useTranslation:()=>({t:(key:string)=>key,i18n:{language:'en',changeLanguage:vi.fn()}})}))

import Accounts from '../../pages/Accounts'
import { getAccount,getAccountRoleBindings,getAccountsPage,getOrganizationScope,getRolesPage } from '../../api/client'
import type { AccountRecord } from '../../types'

const account:AccountRecord={id:'account-2',tenant_id:'tenant-1',username:'operator',display_name:'Fleet Operator',email:'operator@example.com',locale:'zh-CN',timezone:'Asia/Shanghai',status:'active',role_codes:['operator'],scope_types:['organization'],created_at:'2026-07-15T00:00:00Z',updated_at:'2026-07-15T00:00:00Z'}

describe('Accounts',()=>{
  beforeEach(()=>{vi.clearAllMocks();localStorage.clear();localStorage.setItem('access_token','token');localStorage.setItem('user',JSON.stringify({id:'account-1',username:'admin',roles:['admin'],permissions:['account:read','account:write','role:read','role:write']}));vi.mocked(getOrganizationScope).mockResolvedValue({tenant_id:'tenant-1',has_tenant_scope:true,direct_scopes:[{scope_type:'tenant'}],root_organization_ids:['org-1'],organization_ids:['org-1'],organizations:[{id:'org-1',name:'Shanghai Fleet',code:'SH',type:'fleet',path:'/SH',status:'active'}]});vi.mocked(getAccountsPage).mockResolvedValue({items:[account],pagination:{page:1,page_size:20,total:1,total_pages:1}});vi.mocked(getRolesPage).mockResolvedValue({items:[{id:'role-1',tenant_id:'tenant-1',name:'Operator',code:'operator',is_system:true,status:'active',account_binding_count:1,created_at:'',updated_at:''}],pagination:{page:1,page_size:100,total:1,total_pages:1}});vi.mocked(getAccount).mockResolvedValue(account);vi.mocked(getAccountRoleBindings).mockResolvedValue([{role_id:'role-1',role_code:'operator',role_name:'Operator',scope_type:'organization',scope_id:'org-1',scope_name:'Shanghai Fleet'}])})
  it('renders the tenant account workspace and standard filters',async()=>{renderWithProviders(<Accounts/>);expect(await screen.findByText('Fleet Operator')).toBeInTheDocument();expect(screen.getByText('account.title')).toBeInTheDocument();expect(screen.getByText('account.last_login')).toBeInTheDocument();expect(screen.getByRole('button',{name:'account.create'})).toBeInTheDocument()})
  it('opens the detail drawer and displays role scope binding',async()=>{const user=userEvent.setup();renderWithProviders(<Accounts/>);await user.click(await screen.findByRole('button',{name:'common.view'}));expect(await screen.findByText('Shanghai Fleet')).toBeInTheDocument();expect(screen.getByRole('button',{name:'account.manage_bindings'})).toBeInTheDocument();expect(getAccount).toHaveBeenCalledWith('account-2')})
  it('does not load management data without tenant scope',async()=>{vi.mocked(getOrganizationScope).mockResolvedValue({tenant_id:'tenant-1',has_tenant_scope:false,direct_scopes:[{scope_type:'organization',scope_id:'org-1'}],root_organization_ids:['org-1'],organization_ids:['org-1'],organizations:[{id:'org-1',name:'Shanghai Fleet',code:'SH',type:'fleet',path:'/SH',status:'active'}]});renderWithProviders(<Accounts/>);expect(await screen.findByText('account.tenant_scope_required')).toBeInTheDocument();await waitFor(()=>expect(getAccountsPage).not.toHaveBeenCalled())})
})
