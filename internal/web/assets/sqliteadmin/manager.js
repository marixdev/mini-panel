/* Mini Panel SQLite manager. No framework, dynamic HTML, arbitrary URL, or external dependency. */
(() => {
  "use strict";
  const root = document.getElementById("mpn-sqliteadmin");
  if (!root) return;
  const id = (name) => root.querySelector("#sq-" + name);
  const labels = Object.fromEntries([...id("labels").querySelectorAll("[data-label]")].map(e => [e.dataset.label, e.textContent]));
  const t = key => labels[key] || key;
  const scope = {site: root.dataset.site, name: root.dataset.name};
  const MAX_LIMIT = 100, MAX_OFFSET = 1000000, MAX_DELETE = 50, MAX_FILTERS = 12;
  const operators = ["eq","neq","like","lt","lte","gt","gte","null","notnull"];
  const kinds = ["text","integer","real","null","blob"];
  const state = {session:null, tables:[], table:null, data:null, selected:new Set(), filters:[], applied:[], limit:50, offset:0,
    history:[], busy:false, working:false, structure:false, editing:null, confirming:false, sequence:0, retry:null};
  const bytes = value => new TextEncoder().encode(value).length;
  function element(tag, text, cls) {
    const e = document.createElement(tag);
    if (text !== undefined) e.textContent = text;
    if (cls) e.className = cls;
    return e;
  }
  function button(text, fn, cls) {
    const b = element("button", text, cls || "sq-btn");
    b.type = "button"; b.addEventListener("click", fn); return b;
  }
  function setError(message, retry = null) {
    id("error-message").textContent = message || "";
    id("error").hidden = !message;
    id("retry").hidden = !retry;
    state.retry = retry;
  }
  function status(message) {
    id("status").textContent = message || "";
    id("status").hidden = !message;
  }
  function canWrite() {
    return !!state.session?.canWrite && !state.busy && !state.working;
  }
  async function request(url, init) {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 15000);
    try {
      const response = await fetch(url, {
        ...init, credentials:"same-origin", redirect:"error", cache:"no-store",
        headers:{Accept:"application/json", ...(init?.headers || {})}, signal:controller.signal
      });
      if (!(response.headers.get("Content-Type") || "").includes("application/json")) throw Error(t("expired"));
      const data = await response.json();
      if (!response.ok) throw Error(typeof data?.message === "string" ? data.message : t("requestFailed"));
      return data;
    } finally {
      clearTimeout(timeout);
    }
  }
  function command(name, params) {
    if (!state.session) return Promise.reject(Error(t("expired")));
    const body = new URLSearchParams({site:scope.site,name:scope.name,csrf:state.session.csrf,command:name,params:JSON.stringify(params)});
    if (bytes(body.toString()) > 65536) return Promise.reject(Error(t("oversize")));
    return request("/databases/sqlite/api", {method:"POST",body,headers:{"Content-Type":"application/x-www-form-urlencoded;charset=UTF-8"}});
  }
  const message = error => error instanceof Error ? error.message : t("requestFailed");
  function closeActions() {
    state.editing = null; state.confirming = false;
    id("edit").hidden = true; id("confirm").hidden = true;
  }
  function updateControls() {
    const busy = state.busy || state.working;
    const writable = canWrite();
    id("table-wrap").setAttribute("aria-busy", String(state.busy));
    id("refresh").disabled = busy;
    id("structure").disabled = busy;
    id("filter-btn").disabled = busy;
    id("apply-filter").disabled = busy;
    id("clear-filter").disabled = busy;
    id("add-filter").disabled = busy || state.filters.length >= MAX_FILTERS || !state.data?.tableInfo.columns.length;
    id("limit").disabled = busy;
    id("prev").disabled = busy || state.offset === 0;
    id("next").disabled = busy || !state.data?.hasMore || state.offset + (state.data?.rows.length || 0) > MAX_OFFSET;
    id("delete").hidden = !state.session?.canWrite || !state.selected.size;
    id("delete").disabled = !writable;
    id("delete").textContent = t("delete") + " (" + state.selected.size + ")";
    id("save").disabled = !writable;
    id("cancel-edit").disabled = state.working;
    id("cancel-delete").disabled = state.working;
    id("confirm-delete").disabled = !writable || !state.confirming || !state.selected.size;
    id("table-select").disabled = state.working;
    id("table-list").querySelectorAll("button").forEach(b => { b.disabled = state.working; });
    id("body").querySelectorAll("[data-write]").forEach(e => {
      e.disabled = !writable || (e.type === "checkbox" && !e.checked && state.selected.size >= MAX_DELETE);
    });
  }
  function renderTables() {
    const list = id("table-list"), select = id("table-select");
    list.replaceChildren(); select.replaceChildren();
    for (const name of state.tables) {
      const option = element("option", name); option.value = name; select.append(option);
      const b = button(name, () => selectTable(name), "sq-table-link");
      b.setAttribute("aria-current", String(name === state.table)); list.append(b);
    }
    select.value = state.table || "";
  }
  function renderFilters() {
    const list = id("filter-list");
    list.replaceChildren();
    for (const [index, filter] of state.filters.entries()) {
      const row = element("div", undefined, "sq-filter-row");
      const column = element("select", undefined, "sq-field");
      column.setAttribute("aria-label", t("column"));
      for (const c of state.data?.tableInfo.columns || []) {const o=element("option",c.name);o.value=c.name;column.append(o);}
      column.value = filter.column;
      column.addEventListener("change", () => {filter.column=column.value;});
      const operator = element("select",undefined,"sq-field");
      operator.setAttribute("aria-label",t("operator"));
      operators.forEach(op=>{const o=element("option",op);o.value=op;operator.append(o);});
      operator.value=filter.operator;
      const input=element("input",undefined,"sq-field");
      input.type="text";input.maxLength=4096;input.value=filter.value;input.setAttribute("aria-label",t("value"));
      const sync=()=>{input.disabled=operator.value==="null"||operator.value==="notnull";};
      operator.addEventListener("change",()=>{filter.operator=operator.value;sync();});
      input.addEventListener("input",()=>{filter.value=input.value;});sync();
      const remove=button(t("clear"),()=>{state.filters.splice(index,1);renderFilters();updateControls();},"sq-btn sq-danger-text");
      row.append(column,operator,input,remove);list.append(row);
    }
    id("filter-btn").textContent=t("filter")+(state.applied.length?" ("+state.applied.length+")":"");
  }
  function renderData() {
    const head=id("head"), body=id("body");
    head.replaceChildren();body.replaceChildren();
    if (!state.data) return;
    const {tableInfo,rows}=state.data;
    id("table-heading").textContent=state.table;
    id("count").textContent=t("rows")+": "+tableInfo.count;
    const header=element("tr");
    if (state.structure) {
      for (const k of ["column","type","key"]) header.append(element("th",t(k)));
      for (const c of tableInfo.columns) {
        const r=element("tr");r.append(element("td",c.name),element("td",c.dataType),element("td",c.pk||"—"));body.append(r);
      }
    } else {
      if (state.session.canWrite) {const c=element("th","");c.setAttribute("aria-label",t("selectRow"));header.append(c);}
      for (const c of tableInfo.columns) {const th=element("th",c.name); if(c.dataType) th.append(element("small"," "+c.dataType,"sq-muted"));header.append(th);}
      for (const [i,row] of rows.entries()) {
        const r=element("tr");
        if (state.session.canWrite) {
          const td=element("td");
          if (row.key) {
            const checkbox=element("input");checkbox.type="checkbox";checkbox.dataset.write="1";
            checkbox.checked=state.selected.has(row.key);checkbox.setAttribute("aria-label",t("selectRow")+" "+(i+1));
            checkbox.addEventListener("change",()=>{
              if (!canWrite()) {checkbox.checked=state.selected.has(row.key);return;}
              if (checkbox.checked && state.selected.size<MAX_DELETE)state.selected.add(row.key);
              else {state.selected.delete(row.key);checkbox.checked=false;}
              state.confirming=false;id("confirm").hidden=true;updateControls();
            });td.append(checkbox);
          }
          r.append(td);
        }
        for (const c of tableInfo.columns) {
          const td=element("td"), cell=Object.hasOwn(row.values,c.name)?row.values[c.name]:null;
          if(cell){
            const wrapper=element("div",undefined,"sq-cell");
            const value=cell.kind==="null"?t("nullValue"):cell.text;
            const display=element("span",value,"sq-value"+(cell.kind==="null"?" sq-null":""));display.title=value;
            wrapper.append(display);
            if(cell.truncated||cell.kind==="blob")wrapper.append(element("small",t("truncated"),"sq-muted"));
            if(state.session.canWrite&&row.key&&cell.editable&&!cell.truncated&&cell.kind!=="blob"){
              const edit=button(t("edit"),()=>beginEdit(row,c.name,cell),"sq-btn sq-cell-edit");
              edit.dataset.write="1"; edit.setAttribute("aria-label",t("edit")+" "+c.name);wrapper.append(edit);
            }
            td.append(wrapper);
          }
          r.append(td);
        }
        body.append(r);
      }
      if(!rows.length){const r=element("tr");const c=element("td",t("noRows"),"sq-muted");c.colSpan=Math.max(1,header.children.length);r.append(c);body.append(r);}
    }
    head.append(header);
    id("footer").hidden=state.structure;
    id("structure").textContent=t(state.structure?"data":"structure");
    id("structure").setAttribute("aria-pressed",String(state.structure));
    id("range").textContent=(rows.length?state.offset+1:0)+"–"+(rows.length?state.offset+rows.length:0)+" · "+t("rows");
    id("table-panel").hidden=false;
    updateControls();
  }
  function validData(data) {
    if(!data||!Array.isArray(data.rows)||!data.tableInfo||!Array.isArray(data.tableInfo.columns)||
      !Number.isSafeInteger(data.tableInfo.count)||data.tableInfo.count<0||typeof data.hasMore!=="boolean"||
      data.rows.length>MAX_LIMIT||data.tableInfo.columns.length>128)return false;
    if(!data.tableInfo.columns.every(c=>c&&typeof c.name==="string"&&typeof c.dataType==="string"&&Number.isInteger(c.pk)))return false;
    return data.rows.every(r=>r&&(r.key===null||typeof r.key==="string")&&r.values&&typeof r.values==="object"&&
      Object.values(r.values).every(c=>c&&kinds.includes(c.kind)&&typeof c.text==="string"&&typeof c.editable==="boolean"));
  }
  async function fetchPage(offset) {
    if(!state.table)return;
    const sequence=++state.sequence, table=state.table;
    state.offset=Math.max(0,Math.min(MAX_OFFSET,offset));
    state.selected.clear();closeActions();state.data=null;id("table-panel").hidden=true;
    state.busy=true;setError("");status(t("loading"));updateControls();
    try {
      const data=await command("GetTable",{tableName:table,condition:{cases:state.applied,logicalOperator:"and"},limit:state.limit,offset:state.offset});
      if(sequence!==state.sequence)return;
      if(!validData(data))throw Error(t("requestFailed"));
      state.data=data;state.busy=false;status("");renderData();renderFilters();
    } catch(e) {
      if(sequence!==state.sequence)return;
      state.busy=false;status("");setError(message(e),()=>fetchPage(state.offset));updateControls();
    }
  }
  function selectTable(name) {
    if(state.working||!state.tables.includes(name))return;
    state.table=name;state.history=[];state.structure=false;state.filters=[];state.applied=[];state.limit=50;id("limit").value="50";
    id("filters").hidden=true;id("filter-btn").setAttribute("aria-expanded","false");
    renderTables();fetchPage(0);
  }
  function beginEdit(row,column,cell) {
    if(!canWrite()||!row.key||!cell.editable||cell.truncated||cell.kind==="blob")return;
    closeActions();setError("");
    state.editing={key:row.key,column,kind:cell.kind,text:cell.text};
    id("edit-title").textContent=t("edit")+": "+column;
    id("edit-kind").value=cell.kind;id("edit-value").value=cell.text;
    id("edit-value-group").hidden=cell.kind==="null";id("edit").hidden=false;
    id("edit").scrollIntoView({block:"nearest"});
    if(cell.kind!=="null")id("edit-value").focus();else id("edit-kind").focus();
  }
  function submitWrite(command, params, route) {
    const form=element("form");form.method="post";form.action=route;form.hidden=true;
    const values={site:scope.site,name:scope.name,csrf:state.session.csrf,command,params:JSON.stringify(params)};
    if(bytes(new URLSearchParams(values).toString())>65536){setError(t("oversize"));return;}
    for(const [name,value] of Object.entries(values)){const input=element("input");input.type="hidden";input.name=name;input.value=value;form.append(input);}
    document.body.append(form);state.working=true;updateControls();form.submit();
  }
  function save(event) {
    event.preventDefault();if(!state.editing||!canWrite())return;
    const kind=id("edit-kind").value,text=kind==="null"?"":id("edit-value").value;
    if(!kinds.includes(kind)||kind==="blob"||bytes(text)>4096){setError(t("invalidChange"));return;}
    submitWrite("UpdateRow",{tableName:state.table,key:state.editing.key,changes:[{column:state.editing.column,kind,text}]},"/databases/sqlite/update-row");
  }
  function remove() {
    if(!canWrite()||!state.confirming||!state.selected.size||state.selected.size>MAX_DELETE)return;
    submitWrite("DeleteRows",{tableName:state.table,keys:[...state.selected]},"/databases/sqlite/delete-rows");
  }
  async function boot() {
    setError("");status(t("loading"));id("workspace").hidden=true;
    if(!/^[a-zA-Z0-9_-]{1,64}$/.test(scope.site||"")||!/^[a-z0-9][a-z0-9_]{0,31}$/.test(scope.name||"")){
      status("");setError(t("invalid"));return;
    }
    try{
      const session=await request("/databases/sqlite/session?"+new URLSearchParams(scope));
      if(!session||session.site!==scope.site||session.name!==scope.name||typeof session.csrf!=="string"||!session.csrf||typeof session.canWrite!=="boolean")throw Error(t("expired"));
      state.session=session;id("readonly").hidden=session.canWrite;
      const result=await command("ListTables",{});
      if(!Array.isArray(result.tables)||!result.tables.every(n=>typeof n==="string"))throw Error(t("requestFailed"));
      state.tables=result.tables;
      status("");id("workspace").hidden=false;
      const requested=new URLSearchParams(location.search).get("table");
      if(state.tables.length)selectTable(state.tables.includes(requested)?requested:state.tables[0]);else status(t("empty"));
    }catch(e){status("");setError(message(e),boot);}
  }
  id("retry").addEventListener("click",()=>state.retry?.());
  id("table-select").addEventListener("change",e=>selectTable(e.target.value));
  id("refresh").addEventListener("click",()=>fetchPage(state.offset));
  id("structure").addEventListener("click",()=>{state.structure=!state.structure;renderData();});
  id("filter-btn").addEventListener("click",()=>{id("filters").hidden=!id("filters").hidden;id("filter-btn").setAttribute("aria-expanded",String(!id("filters").hidden));});
  id("add-filter").addEventListener("click",()=>{if(state.filters.length<MAX_FILTERS&&state.data?.tableInfo.columns.length){state.filters.push({column:state.data.tableInfo.columns[0].name,operator:"eq",value:""});renderFilters();updateControls();}});
  id("apply-filter").addEventListener("click",()=>{state.applied=state.filters.map(f=>({...f}));state.history=[];fetchPage(0);});
  id("clear-filter").addEventListener("click",()=>{state.filters=[];state.applied=[];state.history=[];fetchPage(0);});
  id("limit").addEventListener("change",()=>{state.limit=Number(id("limit").value);if(!Number.isInteger(state.limit)||state.limit<1||state.limit>MAX_LIMIT)state.limit=50;state.history=[];fetchPage(0);});
  id("prev").addEventListener("click",()=>fetchPage(state.history.pop() ?? 0));
  id("next").addEventListener("click",()=>{if(state.data?.hasMore && state.data.rows.length){state.history.push(state.offset);fetchPage(state.offset+state.data.rows.length);}});
  id("edit-kind").addEventListener("change",()=>{id("edit-value-group").hidden=id("edit-kind").value==="null";});
  id("edit").addEventListener("submit",save);
  id("cancel-edit").addEventListener("click",closeActions);
  id("delete").addEventListener("click",()=>{if(canWrite()&&state.selected.size){closeActions();state.confirming=true;id("confirm-message").textContent=t("confirm")+" ("+state.selected.size+")";id("confirm").hidden=false;updateControls();}});
  id("cancel-delete").addEventListener("click",closeActions);
  id("confirm-delete").addEventListener("click",remove);
  boot();
})();
