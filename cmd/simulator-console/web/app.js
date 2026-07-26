const state={devices:[],selected:null,events:new Map(),scenarios:[],buildInfo:null};
const el=id=>document.getElementById(id);
async function api(path,options={}){
  const response=await fetch(path,{headers:{"Content-Type":"application/json"},...options});
  if(response.status===204)return null;
  const data=await response.json();
  if(!response.ok)throw new Error(data?.error?.message||`HTTP ${response.status}`);
  return data;
}
async function upload(path,formData){
  const response=await fetch(path,{method:"POST",body:formData});
  const data=await response.json();
  if(!response.ok)throw new Error(data?.error?.message||`HTTP ${response.status}`);
  return data;
}
function statusText(value){return({online:"在线",connecting:"连接中",disconnected:"已断开",error:"异常",reporting:"上报中",stopped:"已停止"})[value]||value}
function escapeHTML(value){return String(value??"").replace(/[&<>'"]/g,char=>({"&":"&amp;","<":"&lt;",">":"&gt;","'":"&#39;",'"':"&quot;"})[char])}
function scenarioName(id){return state.scenarios.find(item=>item.id===id)?.name||id}
async function loadBuildInfo(){
  try{
    state.buildInfo=await api("/api/build-info");
    renderBuildInfo();
  }catch(error){
    el("build-info").textContent="Build: unknown";
    el("build-info").title=error.message;
  }
}
function renderBuildInfo(){
  const info=state.buildInfo||{};
  const commit=info.commit&&info.commit!=="unknown"&&info.commit!=="dev"?` · ${info.commit.slice(0,8)}`:"";
  el("build-info").textContent=`Build: ${info.time||"dev"}${commit}`;
  el("build-info").title=`version=${info.version||"dev"} commit=${info.commit||"dev"} time=${info.time||"dev"}`;
}
async function loadScenarios(){
  const data=await api("/api/scenarios");
  state.scenarios=data.items;
  const options=state.scenarios.map(item=>`<option value="${item.id}">${escapeHTML(item.name)}</option>`).join("");
  el("batch-scenario").innerHTML=options;
  el("setting-scenario").innerHTML=options;
}
async function reloadDevices(){
  const data=await api("/api/devices");
  state.devices=data.items;
  if(state.selected&&!state.devices.some(device=>device.id===state.selected))state.selected=null;
  if(!state.selected&&state.devices.length)state.selected=state.devices[0].id;
  render();
}
function render(){
  el("device-total").textContent=state.devices.length;
  el("device-list").innerHTML=state.devices.length?state.devices.map(device=>`<button class="device-row ${device.id===state.selected?"selected":""}" data-device="${device.id}"><strong>${escapeHTML(device.name)}</strong><small>${escapeHTML(device.identity)} · ${escapeHTML(device.signaling_protocol||"JT/T 808")}</small><span class="row-meta"><span class="dot ${device.connection_status}">${statusText(device.connection_status)}</span><small>${statusText(device.reporting_status)}</small></span></button>`).join(""):'<div class="empty">尚未生成设备</div>';
  document.querySelectorAll("[data-device]").forEach(button=>button.onclick=async()=>{
    state.selected=button.dataset.device;
    render();
    try{await loadDeviceEvents(state.selected);renderDetail()}catch(error){setOperation(error.message,true)}
  });
  renderDetail();
}
function renderDetail(){
  const device=state.devices.find(item=>item.id===state.selected);
  el("empty-detail").hidden=!!device;
  el("device-detail").hidden=!device;
  if(!device)return;
  const summary=device.route_summary||{};
  const registration=device.registration||{};
  el("detail-identity").textContent=`${device.identity} · ${device.route_source==="csv"?"CSV 路线":scenarioName(device.scenario)}`;
  el("detail-name").textContent=device.name;
  el("detail-status").textContent=statusText(device.connection_status);
  el("detail-target").textContent=`${device.gateway_host}:${device.gateway_port}`;
  el("detail-reporting").textContent=`${statusText(device.reporting_status)} · ${device.report_interval_seconds}s`;
  el("detail-position").textContent=`${device.latitude.toFixed(5)}, ${device.longitude.toFixed(5)} · ${device.speed.toFixed(1)} km/h`;
  const media=device.media_capability||{};
  el("detail-capability").textContent=`${device.device_type||"mdvr"} · ${device.signaling_protocol||"JT/T 808-2019"} + ${media.protocol||device.media_protocol||"JT/T 1078"}:${media.gateway_port||device.media_gateway_port||1078} · ${media.channel_count||0} 通道`;
  el("detail-route").textContent=`${summary.name||scenarioName(device.scenario)} · ${summary.point_count||0} 点`;
  el("detail-ignition").textContent=device.ignition?"点火":"熄火";
  el("detail-registration").textContent=`${registration.protocol_version||"JT/T 808-2019"} · ${registration.vehicle_identifier||"-"}`;
  el("detail-error").textContent=device.last_error||"-";
  fillSettings(device);
  const events=state.events.get(device.id)||[];
  renderEvents("inbound-events","inbound-count",events.filter(item=>item.direction==="gateway_to_device"));
  renderEvents("outbound-events","outbound-count",events.filter(item=>item.direction==="device_to_gateway"));
  renderEvents("system-events","system-count",events.filter(item=>item.direction==="system"));
  document.querySelectorAll("[data-action]").forEach(button=>{
    const action=button.dataset.action;
    const online=device.connection_status==="online";
    const reporting=device.reporting_status==="reporting";
    button.disabled=(action==="connect"&&online)
      ||(action==="disconnect"&&!online)
      ||(action==="start-reporting"&&(!online||reporting))
      ||(action==="stop-reporting"&&(!online||!reporting))
      ||(action==="send-location"&&!online);
    button.onclick=()=>runAction(device.id,action);
  });
  document.querySelectorAll("[data-alert]").forEach(button=>{
    button.disabled=device.connection_status!=="online";
    button.onclick=()=>triggerAlert(device.id,button.dataset.alert);
  });
  document.querySelectorAll("[data-fault]").forEach(button=>{
    const fault=button.dataset.fault;
    const online=device.connection_status==="online";
    const active=!!device.faults?.[fault];
    if(fault==="stop_heartbeat")button.textContent=active?"恢复心跳":"停止心跳";
    if(fault==="stop_positioning")button.textContent=active?"恢复定位":"停止定位";
    if(fault==="bad_auth")button.textContent=active?"恢复鉴权":"错误鉴权";
    button.disabled=(fault==="disconnect"&&!online)
      ||(fault==="stop_heartbeat"&&!online)
      ||(fault==="abnormal_location"&&!online)
      ||(fault==="bad_auth"&&online);
    button.onclick=()=>injectFault(device,fault);
  });
  el("apply-settings").onclick=()=>applySettings(device);
  el("apply-terminal-params").onclick=()=>applyTerminalParameters(device);
  el("upload-route").onclick=()=>uploadRoute(device);
  renderFaults(device.faults||{});
  renderMedia(device.media_capability||{});
}
function fillSettings(device){
  const registration=device.registration||{};
  el("setting-scenario").value=device.scenario==="csv-route"?"normal":device.scenario;
  el("setting-report-interval").value=String(device.report_interval_seconds||5);
  el("setting-ignition").value=String(!!device.ignition);
  el("reg-version").value=registration.protocol_version||"JT/T 808-2019";
  el("reg-province").value=registration.province_id??0;
  el("reg-city").value=registration.city_id??0;
  el("reg-manufacturer").value=registration.manufacturer_id||"";
  el("reg-model").value=registration.terminal_model||"";
  el("reg-terminal").value=registration.terminal_id||"";
  el("reg-plate-color").value=registration.plate_color||2;
  el("reg-vehicle").value=registration.vehicle_identifier||"";
  fillTerminalParameters(device.terminal_parameters||{});
  const reporting=device.reporting_status==="reporting";
  const online=device.connection_status==="online";
  el("setting-scenario").disabled=reporting;
  el("route-csv").disabled=reporting;
  el("upload-route").disabled=reporting;
  ["reg-province","reg-city","reg-manufacturer","reg-model","reg-terminal","reg-plate-color","reg-vehicle"].forEach(id=>el(id).disabled=online);
  el("route-summary").textContent=routeSummaryText(device.route_summary);
}
function fillTerminalParameters(params){
  el("param-interval").value=params.interval_seconds??"";
  el("param-heartbeat").value=params.heartbeat_interval??"";
  el("param-tcp-timeout").value=params.tcp_timeout??"";
  el("param-server-ip").value=params.server_ip??"";
  el("param-server-port").value=params.server_port??"";
  el("param-apn").value=params.apn??"";
}
function routeSummaryText(summary){
  if(!summary||!summary.point_count)return "尚未加载 CSV 路线";
  const range=`${summary.min_latitude?.toFixed?.(5)},${summary.min_longitude?.toFixed?.(5)} → ${summary.max_latitude?.toFixed?.(5)},${summary.max_longitude?.toFixed?.(5)}`;
  const warning=summary.invalid_rows?`，跳过 ${summary.invalid_rows} 行`:"";
  return `${summary.name} · ${summary.point_count} 点 · ${range}${warning}`;
}
function renderEvents(target,countTarget,events){
  el(countTarget).textContent=events.length;
  const targetEl=el(target);
  targetEl.innerHTML=events.slice(-100).reverse().map(event=>`<div class="event-item"><time>${new Date(event.occurred_at).toLocaleTimeString("zh-CN",{hour12:false})}</time><code>${escapeHTML(event.message_id||"-")}</code><span class="${event.result==="failed"?"failed":""}">${escapeHTML(event.summary)} · ${escapeHTML(event.result)}</span>${event.error?`<small>${escapeHTML(event.error)}</small>`:""}</div>`).join("")||'<div class="empty" style="padding:12px">暂无记录</div>';
}
function renderFaults(faults){
  const labels={bad_auth:"错误鉴权",stop_heartbeat:"停止心跳",stop_positioning:"停止定位"};
  const active=Object.entries(faults).filter(([,enabled])=>enabled).map(([key])=>labels[key]||key);
  el("fault-summary").textContent=active.length?`已启用：${active.join("、")}`:"未启用持续故障";
}
function renderMedia(media){
  el("media-summary").textContent=`${media.protocol||"JT/T 1078"}:${media.gateway_port||1078} · ${media.channel_count||0} 通道`;
  const channels=media.channels||[];
  el("media-channels").innerHTML=channels.map(channel=>`<span>${escapeHTML(channel.name||`CH${channel.id}`)} · ${escapeHTML(channel.status||"configured")}</span>`).join("")||'<span>暂无通道</span>';
}
function setOperation(text,error=false){
  el("operation-status").textContent=text;
  el("operation-status").style.color=error?"#b33a3a":"#66727c";
}
async function runAction(id,action){
  try{
    setOperation("执行中…");
    await api(`/api/devices/${id}/${action}`,{method:"POST"});
    await loadDeviceEvents(id);
    await reloadDevices();
    setOperation("操作完成");
  }catch(error){
    setOperation(error.message,true);
    await reloadDevices();
  }
}
async function triggerAlert(id,alert){
  try{
    setOperation("发送报警…");
    await api(`/api/devices/${id}/trigger-alert`,{method:"POST",body:JSON.stringify({alert})});
    await loadDeviceEvents(id);
    await reloadDevices();
    setOperation("报警已发送");
  }catch(error){
    setOperation(error.message,true);
  }
}
async function injectFault(device,fault){
  try{
    setOperation("注入故障中…");
    const persistent=["stop_heartbeat","stop_positioning","bad_auth"].includes(fault);
    const body=persistent?{fault,enabled:!device.faults?.[fault]}:{fault};
    const updated=await api(`/api/devices/${device.id}/faults`,{method:"POST",body:JSON.stringify(body)});
    state.devices=state.devices.map(item=>item.id===device.id?updated:item);
    await loadDeviceEvents(device.id);
    renderDetail();
    setOperation("故障注入已执行");
  }catch(error){
    setOperation(error.message,true);
    await reloadDevices();
  }
}
async function applySettings(device){
  try{
    setOperation("应用配置中…");
    const body={
      scenario:el("setting-scenario").value,
      report_interval_seconds:Number(el("setting-report-interval").value),
      ignition:el("setting-ignition").value==="true",
      registration:{
        protocol_version:"JT/T 808-2019",
        province_id:Number(el("reg-province").value||0),
        city_id:Number(el("reg-city").value||0),
        manufacturer_id:el("reg-manufacturer").value.trim(),
        terminal_model:el("reg-model").value.trim(),
        terminal_id:el("reg-terminal").value.trim(),
        plate_color:Number(el("reg-plate-color").value||2),
        vehicle_identifier:el("reg-vehicle").value.trim()
      }
    };
    await api(`/api/devices/${device.id}/settings`,{method:"POST",body:JSON.stringify(body)});
    await reloadDevices();
    setOperation("配置已应用");
  }catch(error){
    setOperation(error.message,true);
  }
}
async function applyTerminalParameters(device){
  try{
    setOperation("应用终端参数中…");
    const body={terminal_parameters:{
      interval_seconds:Number(el("param-interval").value),
      heartbeat_interval:Number(el("param-heartbeat").value),
      tcp_timeout:Number(el("param-tcp-timeout").value),
      server_ip:el("param-server-ip").value.trim(),
      server_port:Number(el("param-server-port").value),
      apn:el("param-apn").value.trim()
    }};
    const updated=await api(`/api/devices/${device.id}/settings`,{method:"POST",body:JSON.stringify(body)});
    state.devices=state.devices.map(item=>item.id===device.id?updated:item);
    renderDetail();
    setOperation("终端参数已应用");
  }catch(error){
    setOperation(error.message,true);
  }
}
async function uploadRoute(device){
  try{
    const input=el("route-csv");
    if(!input.files.length)throw new Error("请选择 CSV 路线文件");
    setOperation("加载 CSV 路线…");
    const form=new FormData();
    form.append("file",input.files[0]);
    const data=await upload(`/api/devices/${device.id}/route-csv`,form);
    state.devices=state.devices.map(item=>item.id===device.id?data.device:item);
    input.value="";
    renderDetail();
    setOperation(`CSV 路线已加载：${data.route_summary.point_count} 点`);
  }catch(error){
    setOperation(error.message,true);
  }
}
async function loadDeviceEvents(id){
  const data=await api(`/api/devices/${id}/events`);
  state.events.set(id,data.items);
}
el("batch-form").onsubmit=async event=>{
  event.preventDefault();
  try{
    setOperation("生成中…");
    const data=await api("/api/devices/generate",{method:"POST",body:JSON.stringify({
      gateway_host:el("gateway-host").value.trim(),
      gateway_port:Number(el("gateway-port").value),
      protocol:el("protocol").value,
      scenario:el("batch-scenario").value,
      count:Number(el("device-count").value),
      identity_start:el("identity-start").value.trim()
    })});
    state.devices=data.items;
    state.events.clear();
    state.selected=state.devices[0]?.id||null;
    render();
    setOperation(`已生成 ${state.devices.length} 台设备`);
  }catch(error){
    setOperation(error.message,true);
  }
};
document.querySelectorAll("[data-batch]").forEach(button=>button.onclick=async()=>{
  try{
    setOperation("批量操作中…");
    for(const device of state.devices){
      try{await api(`/api/devices/${device.id}/${button.dataset.batch}`,{method:"POST"})}catch(error){if(!error.message.includes("state conflict"))throw error}
    }
    await reloadDevices();
    setOperation("批量操作完成");
  }catch(error){
    setOperation(error.message,true);
  }
});
el("clear-events").onclick=async()=>{
  await api("/api/events",{method:"DELETE"});
  state.events.clear();
  renderDetail();
  setOperation("日志已清空");
};
function connectStream(){
  const source=new EventSource("/api/events/stream");
  source.onmessage=event=>{
    const item=JSON.parse(event.data);
    const items=state.events.get(item.device_id)||[];
    items.push(item);
    if(items.length>250)items.splice(0,items.length-250);
    state.events.set(item.device_id,items);
    if(item.device_id===state.selected)renderDetail();
    window.clearTimeout(connectStream.refresh);
    connectStream.refresh=window.setTimeout(reloadDevices,200);
  };
  source.onerror=()=>{el("service-state").textContent="事件流重连中"};
  source.onopen=()=>{el("service-state").textContent="Console 在线"};
}
Promise.all([loadBuildInfo(),loadScenarios(),reloadDevices()]).then(async()=>{
  if(state.selected){await loadDeviceEvents(state.selected);renderDetail()}
  connectStream();
}).catch(error=>setOperation(error.message,true));
