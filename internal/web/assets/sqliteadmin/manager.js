/* Mini Panel SQLite manager. No framework, dynamic HTML, arbitrary URL, or external dependency. */
(() => {
  "use strict";
  // Data-only interchange. SQL is parsed into typed values, never executed.
  const transfer = (() => {
    const fail=()=>{throw Error("invalid transfer");};
    const size=s=>new TextEncoder().encode(s).length;
    const integer=/^[+-]?\d+$/, real=/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$/;
    function numeric(s) {
      if(integer.test(s)){
        if(s.length>21)fail();
        const n=BigInt(s);if(n<(-9223372036854775808n)||n>9223372036854775807n)fail();
        return {kind:"integer",text:s};
      }
      if(!real.test(s)||!Number.isFinite(Number(s)))fail();
      return {kind:"real",text:s};
    }
    function checked(c,allowed) {
      if(!c||!allowed.has(c.column)||typeof c.text!=="string"||c.text.includes("\0"))fail();
      const s=c.text;
      switch(c.kind){
        case "null":if(s!=="")fail();break;
        case "text":if(size(s)>4096)fail();break;
        case "integer":if(numeric(s).kind!=="integer")fail();break;
        case "real":if(!real.test(s)||!Number.isFinite(Number(s))||s.length>4096)fail();break;
        case "blob":if(s.length>8192||! /^(?:[0-9a-f]{2})*$/i.test(s))fail();break;
        default:fail();
      }
      return {column:c.column,kind:c.kind,text:s};
    }
    function validate(rows,columns,empty=false) {
      if(!Array.isArray(rows)||(!empty&&!rows.length)||rows.length>100||!columns.length||columns.length>32)fail();
      const allowed=new Set(columns);
      return rows.map(row=>{
        if(!Array.isArray(row)||row.length>columns.length)fail();
        const seen=new Set();return row.map(c=>{const v=checked(c,allowed);if(seen.has(v.column))fail();seen.add(v.column);return v;});
      });
    }
    // RFC 4180 quoting, LF or CRLF, including quoted line breaks.
    // Unquoted empty = NULL; quoted empty = empty TEXT. X'hex' = BLOB.
    function csvRows(source) {
      const rows=[];let row=[],i=0;
      while(i<source.length){
        let value="",quoted=false;
        if(source[i]==='"'){
          quoted=true;i++;let closed=false;
          while(i<source.length){const c=source[i++];if(c!=='"'){value+=c;continue;}
            if(source[i]==='"'){value+='"';i++;}else{closed=true;break;}}
          if(!closed)fail();
        }else{
          const start=i;while(i<source.length&&!/[\r\n,]/.test(source[i])){if(source[i]==='"')fail();i++;}value=source.slice(start,i);
        }
        row.push({value,quoted});if(row.length>32)fail();
        if(i===source.length){rows.push(row);break;}
        if(source[i]===","){i++;if(i===source.length){row.push({value:"",quoted:false});if(row.length>32)fail();rows.push(row);}continue;}
        if(source[i]!=="\r"&&source[i]!=="\n")fail();
        if(source[i++]==="\r"&&source[i]==="\n")i++;
        rows.push(row);row=[];if(rows.length>101)fail();
      }
      if(rows.length>101)fail();return rows;
    }
    function csvImport(source,columns) {
      const rows=csvRows(source),header=rows.shift()?.map(c=>c.value)||[];
      if(!header.length||new Set(header).size!==header.length||header.some(c=>!columns.includes(c)))fail();
      return rows.map(row=>{
        if(row.length!==header.length)fail();
        return row.map(({value,quoted},i)=>{
          let cell={kind:"text",text:value};
          if(!quoted){
            if(value==="")cell={kind:"null",text:""};
            else if(/^X'(?:[0-9a-f]{2})*'$/i.test(value))cell={kind:"blob",text:value.slice(2,-1)};
            else if(real.test(value))cell=numeric(value);
          }
          return {column:header[i],...cell};
        });
      });
    }
    function sqlImport(source,table,columns) {
      let i=0;const rows=[];
      function skip(){while(i<source.length){if(/\s/.test(source[i])){i++;continue;}
        if(source.startsWith("--",i)){const n=source.indexOf("\n",i+2);i=n<0?source.length:n+1;continue;}
        if(source.startsWith("/*",i)){const n=source.indexOf("*/",i+2);if(n<0)fail();i=n+2;continue;}break;}}
      function match(re){skip();re.lastIndex=i;const m=re.exec(source);if(!m)return null;i=re.lastIndex;return m[0];}
      function need(re){const m=match(re);if(m===null)fail();return m;}
      function quoted(end){let value="";while(i<source.length){const c=source[i++];if(c!==end){value+=c;continue;}if(end!=="]"&&source[i]===end){value+=end;i++;continue;}return value;}fail();}
      function ident(){skip();const c=source[i];if(c==='"'||c==='`'||c==="["){i++;return quoted(c==="["?"]":c);}return need(/[a-z_][a-z0-9_$]*/iy);}
      function literal(){skip();
        if(source[i]==="'"){i++;return {kind:"text",text:quoted("'")};}
        if(/^[xX]'/.test(source.slice(i,i+2))){i+=2;const start=i;while(i<source.length&&/[0-9a-f]/i.test(source[i]))i++;const hex=source.slice(start,i);if(source[i++]!=="'")fail();return {kind:"blob",text:hex};}
        if(match(/NULL\b/iy)!==null)return {kind:"null",text:""};
        return numeric(need(/[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?/y));
      }
      skip();while(i<source.length){
        need(/INSERT\b/iy);need(/INTO\b/iy);if(ident()!==table)fail();
        let fields=columns;
        if(match(/\(/y)!==null){fields=[ident()];while(match(/,/y)!==null){if(fields.length>=32)fail();fields.push(ident());}need(/\)/y);}
        if(!fields.length||new Set(fields).size!==fields.length||fields.some(c=>!columns.includes(c)))fail();
        need(/VALUES\b/iy);
        do{need(/\(/y);const row=fields.map((column,n)=>{if(n)need(/,/y);return {column,...literal()};});need(/\)/y);
          rows.push(row);if(rows.length>100)fail();
        }while(match(/,/y)!==null);
        skip();if(i<source.length)need(/;/y);skip();
      }
      return rows;
    }
    function parse(format,source,table,columns) {
      if(size(source)>65536||source.includes("\0"))fail();
      source=source.replace(/^\uFEFF/,"");
      let rows;
      if(format==="json"){const data=JSON.parse(source);if(data?.format!=="mpn-sqlite-v1")fail();rows=data.rows;}
      else if(format==="csv")rows=csvImport(source,columns);
      else if(format==="sql")rows=sqlImport(source,table,columns);
      else fail();
      return validate(rows,columns);
    }
    const csvQuote=s=>'"'+s.replaceAll('"','""')+'"';
    const sqlIdent=s=>'"'+s.replaceAll('"','""')+'"';
    function scalar(c,format){
      switch(c.kind){
        case "null":return format==="csv"?"":"NULL";
        case "text":return format==="csv"?csvQuote(c.text):"'"+c.text.replaceAll("'","''")+"'";
        case "blob":return "X'"+c.text+"'";
        case "real":return integer.test(c.text)?c.text+".0":c.text;
        default:return c.text;
      }
    }
    function serialize(format,data,table){
      if(data?.format!=="mpn-sqlite-v1"||data.table!==table||!Array.isArray(data.columns)||!Number.isInteger(data.nextOffset))fail();
      const names=data.columns.map(c=>c.name);
      if(new Set(names).size!==names.length||names.some(c=>typeof c!=="string"||c.includes("\0")))fail();
      const rows=validate(data.rows,names,true);
      if(rows.some(row=>row.length!==names.length))fail();
      if(format==="json")return JSON.stringify(data,null,2);
      if(format==="csv")return names.map(csvQuote).join(",")+"\r\n"+rows.map(row=>{const by=new Map(row.map(c=>[c.column,c]));return names.map(n=>scalar(by.get(n),"csv")).join(",");}).join("\r\n")+(rows.length?"\r\n":"");
      if(format==="sql")return rows.map(row=>"INSERT INTO "+sqlIdent(table)+" ("+row.map(c=>sqlIdent(c.column)).join(", ")+") VALUES ("+row.map(c=>scalar(c,"sql")).join(", ")+");\n").join("");
      fail();
    }
    return {parse,serialize};
  })();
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
    history:[], schemaKey:null, advanced:null, busy:false, working:false, structure:false, editing:null, confirming:false, sequence:0, retry:null};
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
    state.advanced=null; id("advanced").hidden=true;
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
    const schemaAvailable=!!state.data?.tableInfo.canAlter && !!state.data?.tableInfo.schemaKey;
    id("create-table").hidden=!state.session?.canWrite||!state.schemaKey;
    id("create-table").disabled=!writable;
    for(const name of ["insert","schema","import"]){id(name).hidden=!state.session?.canWrite||!schemaAvailable;id(name).disabled=!writable;}
    id("export").hidden=!schemaAvailable;id("export").disabled=busy;
    id("advanced-submit").disabled=busy;
    id("advanced-cancel").disabled=state.working;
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
  function field(parent,label,control) {
    const wrapper=element("label",undefined,"sq-advanced-field");control.setAttribute("aria-label",label);wrapper.append(element("span",label,"sq-label"),control);parent.append(wrapper);return control;
  }
  function textInput(value="",max=128) {
    const input=element("input",undefined,"sq-field");input.type="text";input.value=value;input.maxLength=max;return input;
  }
  function pick(options) {
    const select=element("select",undefined,"sq-field");
    for(const [value,label] of options){const option=element("option",label);option.value=value;select.append(option);}return select;
  }
  function kindValue(parent,label,allowDefault=true) {
    const opts=(allowDefault?[["default",t("useDefault")]]:[]).concat([["null","NULL"],["text","TEXT"],["integer","INTEGER"],["real","REAL"],["blob","BLOB (HEX)"]]);
    const row=element("div",undefined,"sq-advanced-value");parent.append(row);
    const kind=field(row,label,pick(opts)), text=field(row,t("value"),textInput("",8192));
    const sync=()=>{text.parentElement.hidden=kind.value==="default"||kind.value==="null";};kind.addEventListener("change",sync);sync();
    return ()=>kind.value==="default"?null:{kind:kind.value,text:kind.value==="null"?"":text.value};
  }
  function showAdvanced(title,submitLabel,action) {
    closeActions();setError("");state.advanced=action;
    id("advanced-title").textContent=title;id("advanced-submit").textContent=submitLabel;
    id("advanced-fields").replaceChildren();id("advanced-note").textContent="";id("advanced").hidden=false;
    id("advanced").scrollIntoView({block:"nearest"});updateControls();return id("advanced-fields");
  }
  function definition(parent,adding,onRemove) {
    const card=element("div",undefined,"sq-definition"), row=element("div",undefined,"sq-definition-row");card.append(row);parent.append(card);
    const name=field(row,t("column"),textInput()), type=field(row,t("type"),pick(["TEXT","INTEGER","REAL","BLOB","NUMERIC"].map(v=>[v,v])));
    name.required=true;
    const flags=element("div",undefined,"sq-actions");card.append(flags);
    const check=(label)=>{const input=element("input");input.type="checkbox";const wrap=element("label",undefined,"sq-check");wrap.append(input,element("span",label));flags.append(wrap);return input;};
    const pk=adding?null:check(t("key")), nn=check(t("notNull")), unique=adding?null:check(t("unique"));
    const value=kindValue(card,t("defaultValue"));
    if(onRemove)flags.append(button(t("clear"),()=>onRemove(card),"sq-btn sq-danger-text"));
    return ()=>({name:name.value,type:type.value,primary:!!pk?.checked,notNull:nn.checked,unique:!!unique?.checked,default:value()});
  }
  function createTable() {
    if(!canWrite()||!state.schemaKey)return;
    const readers=new Map(), host=showAdvanced(t("createTable"),t("save"),()=>submitWrite("CreateTable",{tableName:name.value,schemaKey:state.schemaKey,definitions:[...readers.values()].map(read=>read())},"/databases/sqlite/schema"));
    const name=field(host,t("tableName"),textInput());name.required=true;
    const columns=element("div",undefined,"sq-advanced-columns");host.append(columns);
    const add=()=>{if(readers.size>=32)return;const read=definition(columns,false,card=>{if(readers.size>1){readers.delete(card);card.remove();}});readers.set(columns.lastElementChild,read);};
    add();host.append(button(t("addColumn"),add));
  }
  function schemaAction() {
    if(!canWrite()||!state.data?.tableInfo.schemaKey)return;
    const table=state.table,key=state.data.tableInfo.schemaKey,cols=state.data.tableInfo.columns;let build=()=>null;
    const host=showAdvanced(t("changeSchema"),t("save"),()=>{
      const result=build();if(!result)return;
      submitWrite(result.command,{tableName:table,schemaKey:key,...result.params},result.command.startsWith("Drop")?"/databases/sqlite/drop-schema":"/databases/sqlite/schema");
    });
    const mode=field(host,t("changeSchema"),pick([["RenameTable",t("renameTable")],["AddColumn",t("addColumn")],["RenameColumn",t("renameColumn")],["DropColumn",t("dropColumn")],["DropTable",t("dropTable")]]));
    const detail=element("div",undefined,"sq-advanced-columns");host.append(detail);
    function render(){
      detail.replaceChildren();const c=mode.value;id("advanced-submit").textContent=t(c==="DropTable"?"dropTable":c==="DropColumn"?"dropColumn":"save");id("advanced-note").textContent=c.startsWith("Drop")?t("schemaWarning"):"";
      if(c==="AddColumn"){const read=definition(detail,true);build=()=>({command:c,params:{definitions:[read()]}});return;}
      const column=c==="RenameColumn"||c==="DropColumn"?field(detail,t("column"),pick(cols.map(v=>[v.name,v.name]))):null;
      if(c.startsWith("Rename")){const name=field(detail,t("newName"),textInput());name.required=true;build=()=>({command:c,params:{columnName:column?.value||"",newName:name.value}});}
      else{const expected=element("p",table,"sq-muted"),confirm=field(detail,t("typeName"),textInput());confirm.required=true;detail.prepend(expected);const sync=()=>expected.textContent=column?.value||table;if(column)column.addEventListener("change",sync);sync();build=()=>{if(confirm.value!==expected.textContent){setError(t("invalidChange"));return null;}return {command:c,params:{columnName:column?.value||"",confirm:confirm.value}};};}
    }
    mode.addEventListener("change",render);render();
  }
  function insertRow(){
    if(!canWrite()||!state.data?.tableInfo.schemaKey)return;
    const table=state.table,key=state.data.tableInfo.schemaKey,readers=[];
    const host=showAdvanced(t("insertRow"),t("save"),()=>submitWrite("InsertRows",{tableName:table,schemaKey:key,records:[readers.map(read=>read()).filter(Boolean)]},"/databases/sqlite/insert-rows"));
    for(const c of state.data.tableInfo.columns){const read=kindValue(host,c.name+" · "+c.dataType);readers.push(()=>{const value=read();return value?{column:c.name,...value}:null;});}
  }
  const transferFormats=[["json","JSON"],["csv","CSV"],["sql","SQL"]];
  function importData(){
    if(!canWrite()||!state.data?.tableInfo.schemaKey)return;
    const table=state.table,key=state.data.tableInfo.schemaKey,columns=state.data.tableInfo.columns.map(c=>c.name);
    let records=null,generation=0;
    const host=showAdvanced(t("importData"),t("importData"),()=>{if(!records){setError(t("invalidChange"));return;}submitWrite("InsertRows",{tableName:table,schemaKey:key,records},"/databases/sqlite/insert-rows");});
    const format=field(host,t("format"),pick(transferFormats));
    const file=element("input",undefined,"sq-field");file.type="file";field(host,t("chooseDataFile"),file);
    const action=state.advanced;
    function reset(){generation++;records=null;file.value="";file.accept="."+format.value;id("advanced-submit").textContent=t("importData")+" "+format.value.toUpperCase();id("advanced-note").textContent=t(format.value==="json"?"importHint":format.value+"Hint");setError("");}
    format.addEventListener("change",reset);reset();
    file.addEventListener("change",async()=>{
      records=null;const stamp=++generation,picked=file.files?.[0],kind=format.value;if(!picked)return;
      try{
        if(picked.size>65536){setError(t("oversize"));return;}
        const source=new TextDecoder("utf-8",{fatal:true}).decode(await picked.arrayBuffer());
        if(state.advanced!==action||stamp!==generation)return;
        records=transfer.parse(kind,source,table,columns);
        const params={tableName:table,schemaKey:key,records};
        if(bytes(new URLSearchParams({...scope,csrf:state.session.csrf,command:"InsertRows",params:JSON.stringify(params)}).toString())>65536){records=null;setError(t("oversize"));return;}
        id("advanced-note").textContent=t("rows")+": "+records.length;setError("");
      }catch(e){if(state.advanced===action&&stamp===generation){records=null;setError(t("transferInvalid"));}}
    });
  }
  function exportData(){
    if(!state.data?.tableInfo.schemaKey||state.busy)return;
    const table=state.table,filter=state.applied.map(f=>({...f}));
    const host=showAdvanced(t("exportData"),t("exportData"),async()=>{
      const start=Number(offset.value),kind=format.value;if(!Number.isInteger(start)||start<0||start>MAX_OFFSET){setError(t("invalidPage"));return;}
      const action=state.advanced;state.working=true;format.disabled=true;updateControls();setError("");
      try{
        const data=await command("ExportRows",{tableName:table,condition:{cases:filter,logicalOperator:"and"},limit:state.limit,offset:start});
        if(state.advanced!==action)return;
        let content;try{content=transfer.serialize(kind,data,table);}catch{throw Error(t("transferInvalid"));}
        const url=URL.createObjectURL(new Blob([content],{type:{"json":"application/json","csv":"text/csv;charset=utf-8","sql":"application/sql"}[kind]}));
        const a=element("a");a.href=url;a.download=table.replace(/[^a-zA-Z0-9_-]/g,"_")+"-"+start+"."+kind;a.hidden=true;document.body.append(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(url),1000);
        offset.value=String(data.nextOffset);id("advanced-note").textContent=t("rows")+": "+data.rows.length+" · "+t(data.hasMore?"exportMore":"exportDone")+(kind==="csv"?" · "+t("csvExportHint"):"");
      }catch(e){setError(message(e));}finally{state.working=false;format.disabled=false;updateControls();}
    });
    const format=field(host,t("format"),pick(transferFormats));
    const offset=element("input",undefined,"sq-field");offset.type="number";offset.min="0";offset.max=String(MAX_OFFSET);offset.value=String(state.offset);field(host,t("offset"),offset);
    const sync=()=>{id("advanced-submit").textContent=t("exportData")+" "+format.value.toUpperCase();id("advanced-note").textContent=t("exportHint")+(format.value==="csv"?" · "+t("csvExportHint"):"");};format.addEventListener("change",sync);sync();
  }
  id("advanced").addEventListener("submit",event=>{event.preventDefault();if(!state.busy&&!state.working)state.advanced?.();});
  id("advanced-cancel").addEventListener("click",closeActions);
  id("create-table").addEventListener("click",createTable);
  id("schema").addEventListener("click",schemaAction);
  id("insert").addEventListener("click",insertRow);
  id("import").addEventListener("click",importData);
  id("export").addEventListener("click",exportData);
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
      state.tables=result.tables;state.schemaKey=typeof result.schemaKey==="string"?result.schemaKey:null;updateControls();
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
