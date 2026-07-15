import { beforeEach,describe,expect,it,vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client',()=>({getOrganizationScope:vi.fn(),getRolesPage:vi.fn(),getRole:vi.fn(),getPermissions:vi.fn(),createRole:vi.fn(),updateRole:vi.fn(),archiveRole:vi.fn(),replaceRolePermissions:vi.fn()}))
vi.mock('react-i18next',()=>({useTranslation:()=>({t:(key:string)=>key,i18n:{language:'en',changeLanguage:vi.fn()}})}))
import Roles from '../../pages/Roles'
import { getOrganizationScope,getPermissions,getRole,getRolesPage,replaceRolePermissions } from '../../api/client'
import type { PermissionRecord,RoleRecord } from '../../types'

const permission:PermissionRecord={id:'permission-1',name:'asset:read',code:'asset:read',module:'asset',description:'Read assets'}
const role:RoleRecord={id:'role-1',tenant_id:'tenant-1',name:'Fleet Viewer',code:'fleet_viewer',description:'Read fleet',is_system:false,status:'active',permissions:[permission],permission_count:1,account_binding_count:0,created_at:'2026-07-15T00:00:00Z',updated_at:'2026-07-15T00:00:00Z'}
describe('Roles',()=>{beforeEach(()=>{vi.clearAllMocks();localStorage.clear();localStorage.setItem('access_token','token');localStorage.setItem('user',JSON.stringify({id:'account-1',username:'admin',roles:['admin'],permissions:['role:read','role:write']}));vi.mocked(getOrganizationScope).mockResolvedValue({tenant_id:'tenant-1',has_tenant_scope:true,direct_scopes:[{scope_type:'tenant'}],root_organization_ids:[],organization_ids:[],organizations:[]});vi.mocked(getRolesPage).mockResolvedValue({items:[role],pagination:{page:1,page_size:20,total:1,total_pages:1}});vi.mocked(getRole).mockResolvedValue(role);vi.mocked(getPermissions).mockResolvedValue([permission]);vi.mocked(replaceRolePermissions).mockResolvedValue(role)})
it('renders the role resource workspace',async()=>{renderWithProviders(<Roles/>);expect(await screen.findByText('Fleet Viewer')).toBeInTheDocument();expect(screen.getByText('role.title')).toBeInTheDocument();expect(screen.getByText('role.bindings')).toBeInTheDocument();expect(screen.getByRole('button',{name:'role.create'})).toBeInTheDocument()})
it('opens role detail and permission editor',async()=>{const user=userEvent.setup();renderWithProviders(<Roles/>);await user.click(await screen.findByRole('button',{name:'common.view'}));expect(await screen.findByText('asset:read')).toBeInTheDocument();await user.click(screen.getByRole('button',{name:'role.manage_permissions'}));expect(screen.getByRole('checkbox')).toBeChecked();await user.click(screen.getByRole('button',{name:'common.save'}));expect(replaceRolePermissions).toHaveBeenCalledWith('role-1',['permission-1'])})
it('keeps system roles read only',async()=>{vi.mocked(getRolesPage).mockResolvedValue({items:[{...role,is_system:true}],pagination:{page:1,page_size:20,total:1,total_pages:1}});vi.mocked(getRole).mockResolvedValue({...role,is_system:true});const user=userEvent.setup();renderWithProviders(<Roles/>);await user.click(await screen.findByRole('button',{name:'common.view'}));expect((await screen.findAllByText('role.system')).length).toBeGreaterThan(0);expect(screen.queryByRole('button',{name:'role.manage_permissions'})).not.toBeInTheDocument()})})
