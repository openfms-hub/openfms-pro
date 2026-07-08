import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'

const resources = {
  en: {
    translation: {
      app: { title: 'OpenFMS', subtitle: 'Fleet Management' },
      nav: { map: 'Map', devices: 'Devices', vehicles: 'Vehicles', fleets: 'Fleets', alerts: 'Alerts', alert_rules: 'Alert Rules', geofences: 'Geofences', unknown_devices: 'Unknown Devices', tracks: 'Track History', users: 'Users' },
      status: { online: 'Online', offline: 'Offline', alert: 'Alert', online_count: 'Online', alert_count: 'Alerts' },
      device: {
        title: 'Devices', name: 'Name', device_id: 'Device ID', phone: 'Phone', protocol: 'Protocol', status: 'Status', vehicle: 'Vehicle',
        model: 'Model', type: 'Type', asset: 'Asset',
        search: 'Search devices...', bind: 'Bind', unbind: 'Unbind', delete: 'Delete', create: 'Add Device', edit: 'Edit Device',
        detail: 'Device Details', location: 'Location', track: 'Track', stats: 'Statistics', no_data: 'No devices found',
      },
      vehicle: {
        title: 'Vehicles', plate: 'Plate', model: 'Model', brand: 'Brand', color: 'Color', fleet: 'Fleet', device: 'Device',
        name: 'Name', status: 'Status', lifecycle: 'Lifecycle',
        create: 'Add Vehicle', edit: 'Edit Vehicle', delete: 'Delete', no_data: 'No vehicles found',
      },
      asset_detail: {
        profile: 'Profile', current_state: 'Current State', bound_devices: 'Bound Devices', open_alerts: 'Open Alerts',
        view_track: 'View Track', online_status: 'Online', motion_status: 'Motion', last_seen: 'Last Seen',
        speed: 'Speed', heading: 'Heading', display_position: 'Display Position', ignition: 'Ignition',
        fuel: 'Fuel', odometer: 'Odometer', binding_role: 'Binding Role', no_state: 'No current state',
        no_bound_devices: 'No bound devices', no_open_alerts: 'No open alerts', alert_title: 'Title',
        alert_type: 'Type', alert_severity: 'Severity', alert_time: 'Time',
      },
      device_detail: {
        profile: 'Profile', lifecycle: 'Lifecycle', serial_no: 'Serial No.', bound_asset: 'Bound Asset',
        asset_name: 'Asset', asset_code: 'Asset Code', asset_type: 'Asset Type', latest_telemetry: 'Latest Telemetry',
        last_seen: 'Last Seen', position: 'Position', speed: 'Speed', heading: 'Heading', ignition: 'Ignition',
        fuel: 'Fuel', identities: 'Identities', identity_type: 'Type', identity_raw: 'Raw Value',
        identity_normalized: 'Normalized Value', components: 'Components', component_name: 'Name',
        component_type: 'Type', semantic_type: 'Semantic Type', channel: 'Channel',
        no_bound_asset: 'No bound asset', no_latest_telemetry: 'No latest telemetry',
        no_identities: 'No identities', no_components: 'No components',
      },
      fleet: {
        title: 'Fleets', name: 'Name', description: 'Description', vehicle_count: 'Vehicles',
        code: 'Code', path: 'Path', status: 'Status',
        create: 'Create Fleet', edit: 'Edit Fleet', delete: 'Delete', no_data: 'No fleets',
        stats: { online_rate: 'Online Rate', alerts: 'Alerts', mileage: 'Mileage' },
      },
      alert: {
        title: 'Alerts', type: 'Type', severity: 'Severity', detail: 'Detail', time: 'Time',
        status: 'Status', title_text: 'Title',
        acknowledge: 'Acknowledge', acknowledged: 'Acknowledged', no_data: 'No alerts',
        types: { overspeed: 'Overspeed', geofence_enter: 'Geofence Enter', geofence_exit: 'Geofence Exit', offline: 'Offline' },
        severities: { info: 'Info', warning: 'Warning', critical: 'Critical' },
      },
      alert_rule: {
        title: 'Alert Rules', create: 'Create Rule', edit: 'Edit', enabled: 'Enabled',
        name: 'Name', type: 'Type', severity: 'Severity', condition: 'Condition JSON',
        invalid_json: 'Invalid JSON condition', no_data: 'No alert rules',
      },
      geofence: {
        title: 'Geofences', name: 'Name', description: 'Description', geometry: 'Geometry',
        type: 'Type', status: 'Status', scope: 'Scope',
        create: 'Create Geofence', edit: 'Edit Geofence', delete: 'Delete', no_data: 'No geofences',
      },
      unknown_device: {
        title: 'Unknown Devices', protocol: 'Protocol', identity_type: 'Identity Type', raw_value: 'Raw Value',
        normalized_value: 'Normalized Value', status: 'Status', first_seen: 'First Seen', last_seen: 'Last Seen',
        count: 'Count', status_filter: 'Status Filter', status_new: 'New', status_ignored: 'Ignored',
        status_blocked: 'Blocked', status_claimed: 'Claimed', claim: 'Claim', ignore: 'Ignore', block: 'Block',
        device_id: 'Device ID', identity_id: 'Identity ID', claim_mode: 'Claim Mode',
        claim_as_new_device: 'Claim as New Device', claim_existing_device: 'Claim Existing Device',
        device_name: 'Device Name', existing_device_id: 'Existing Device ID',
        optional_asset_id: 'Optional Asset ID', recent_observations: 'Recent Observations',
        no_data: 'No unknown devices',
      },
      track_history: {
        title: 'Track History', asset: 'Asset', select_asset: 'Select asset', from: 'From', to: 'To',
        query: 'Query', view_asset: 'View Asset', points: 'Track Points', point_count: 'Point count',
        time: 'Time', speed: 'Speed', heading: 'Heading', longitude: 'Longitude', latitude: 'Latitude',
        coord_system: 'Coord System', no_data: 'No track points',
      },
      auth: {
        login: 'Login', logout: 'Logout', username: 'Username', password: 'Password', submit: 'Sign In',
        error: 'Invalid username or password',
      },
      scope: {
        no_scope: 'No visible business scope',
        permission_denied: 'Permission denied or resource not found',
        organization_filter: 'Organization',
        all_organizations: 'All organizations',
      },
      common: {
        loading: 'Loading...', error: 'Error', save: 'Save', cancel: 'Cancel', confirm: 'Confirm',
        search: 'Search', filter: 'Filter', page: 'Page', total: 'Total', back: 'Back', action: 'Action',
        confirm_delete: 'Are you sure you want to delete this item?',
      },
    },
  },
  zh: {
    translation: {
      app: { title: 'OpenFMS', subtitle: '车队管理系统' },
      nav: { map: '地图', devices: '设备', vehicles: '车辆', fleets: '车队', alerts: '告警', alert_rules: '告警规则', geofences: '围栏', unknown_devices: '未知设备', tracks: '历史轨迹', users: '用户' },
      status: { online: '在线', offline: '离线', alert: '告警', online_count: '在线设备', alert_count: '告警数' },
      device: {
        title: '设备管理', name: '名称', device_id: '设备ID', phone: '电话号码', protocol: '协议', status: '状态', vehicle: '绑定车辆',
        model: '型号', type: '类型', asset: '资产',
        search: '搜索设备...', bind: '绑定', unbind: '解绑', delete: '删除', create: '添加设备', edit: '编辑设备',
        detail: '设备详情', location: '当前位置', track: '轨迹回放', stats: '统计数据', no_data: '暂无设备',
      },
      vehicle: {
        title: '车辆管理', plate: '车牌号', model: '型号', brand: '品牌', color: '颜色', fleet: '所属车队', device: '绑定设备',
        name: '名称', status: '状态', lifecycle: '生命周期',
        create: '添加车辆', edit: '编辑车辆', delete: '删除', no_data: '暂无车辆',
      },
      asset_detail: {
        profile: '资产档案', current_state: '实时状态', bound_devices: '绑定设备', open_alerts: '未关闭告警',
        view_track: '查看轨迹', online_status: '在线状态', motion_status: '运动状态', last_seen: '最后上报',
        speed: '速度', heading: '方向', display_position: '显示坐标', ignition: '点火', fuel: '油量',
        odometer: '里程', binding_role: '绑定角色', no_state: '暂无实时状态', no_bound_devices: '暂无绑定设备',
        no_open_alerts: '暂无未关闭告警', alert_title: '标题', alert_type: '类型', alert_severity: '级别', alert_time: '时间',
      },
      device_detail: {
        profile: '设备档案', lifecycle: '生命周期', serial_no: '序列号', bound_asset: '绑定资产',
        asset_name: '资产', asset_code: '资产编码', asset_type: '资产类型', latest_telemetry: '最新遥测',
        last_seen: '最后上报', position: '位置', speed: '速度', heading: '方向', ignition: '点火',
        fuel: '油量', identities: '设备身份', identity_type: '身份类型', identity_raw: '原始值',
        identity_normalized: '归一化值', components: '设备组件', component_name: '名称',
        component_type: '组件类型', semantic_type: '语义类型', channel: '通道',
        no_bound_asset: '暂无绑定资产', no_latest_telemetry: '暂无最新遥测',
        no_identities: '暂无设备身份', no_components: '暂无设备组件',
      },
      fleet: {
        title: '车队管理', name: '名称', description: '描述', vehicle_count: '车辆数',
        code: '编码', path: '路径', status: '状态',
        create: '创建车队', edit: '编辑车队', delete: '删除', no_data: '暂无车队',
        stats: { online_rate: '在线率', alerts: '告警数', mileage: '里程统计' },
      },
      alert: {
        title: '告警中心', type: '类型', severity: '严重程度', detail: '详情', time: '时间',
        status: '状态', title_text: '标题',
        acknowledge: '确认', acknowledged: '已确认', no_data: '暂无告警',
        types: { overspeed: '超速', geofence_enter: '驶入围栏', geofence_exit: '驶出围栏', offline: '离线' },
        severities: { info: '信息', warning: '警告', critical: '严重' },
      },
      alert_rule: {
        title: '告警规则', create: '创建规则', edit: '编辑', enabled: '启用',
        name: '名称', type: '类型', severity: '严重程度', condition: '条件 JSON',
        invalid_json: '条件 JSON 格式错误', no_data: '暂无告警规则',
      },
      geofence: {
        title: '地理围栏', name: '名称', description: '描述', geometry: '几何形状',
        type: '类型', status: '状态', scope: '范围',
        create: '创建围栏', edit: '编辑围栏', delete: '删除', no_data: '暂无围栏',
      },
      unknown_device: {
        title: '未知设备治理', protocol: '协议', identity_type: '身份类型', raw_value: '原始值',
        normalized_value: '归一化值', status: '状态', first_seen: '首次出现', last_seen: '最后出现',
        count: '次数', status_filter: '状态筛选', status_new: '新增', status_ignored: '已忽略',
        status_blocked: '已阻断', status_claimed: '已认领', claim: '认领', ignore: '忽略', block: '阻断',
        device_id: '设备ID', identity_id: '设备身份ID', claim_mode: '认领方式',
        claim_as_new_device: '作为新设备认领', claim_existing_device: '认领到已有设备',
        device_name: '设备名称', existing_device_id: '已有设备ID',
        optional_asset_id: '可选资产ID', recent_observations: '最近观测',
        no_data: '暂无未知设备',
      },
      track_history: {
        title: '历史轨迹', asset: '资产', select_asset: '请选择资产', from: '开始时间', to: '结束时间',
        query: '查询', view_asset: '查看资产', points: '轨迹点', point_count: '轨迹点数',
        time: '时间', speed: '速度', heading: '方向', longitude: '经度', latitude: '纬度',
        coord_system: '坐标系', no_data: '暂无轨迹点',
      },
      auth: {
        login: '登录', logout: '退出', username: '用户名', password: '密码', submit: '登录',
        error: '用户名或密码错误',
      },
      scope: {
        no_scope: '暂无可见业务范围',
        permission_denied: '无权限或资源不存在',
        organization_filter: '组织',
        all_organizations: '全部组织',
      },
      common: {
        loading: '加载中...', error: '错误', save: '保存', cancel: '取消', confirm: '确认',
        search: '搜索', filter: '筛选', page: '第', total: '共', back: '返回', action: '操作',
        confirm_delete: '确定要删除此项吗？',
      },
    },
  },
}

i18n.use(initReactI18next).init({
  resources,
  lng: localStorage.getItem('lang') || navigator.language.startsWith('zh') ? 'zh' : 'en',
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
})

export default i18n
