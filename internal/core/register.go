// Package core registers Core Docked Apps (IAM Admin, App Inventory, Audit Log Viewer).
package core

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/store"
)

// Register installs core Docked Apps into the inventory and returns HTTP handlers keyed by instance id.
func Register(ctx context.Context, st store.Store) (map[string]http.Handler, error) {
	handlers := map[string]http.Handler{
		"iam":       http.HandlerFunc(serveIAM),
		"inventory": http.HandlerFunc(serveInventory),
		"audit":     http.HandlerFunc(serveAudit),
		"apidocs":   http.HandlerFunc(serveAPIDocs),
	}
	defs := []struct {
		id   string
		doc  discovery.Document
		perm discovery.PermissionsCatalog
	}{
		{
			id: "iam",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "IAM Admin", Version: "0.1.0",
				UIMode: "server-rendered",
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "Users & Permissions", Path: "/", RequiredPermission: "/iam/*", Order: 10, Icon: "users"},
				},
				Routes: []discovery.Route{
					{Path: "/*", Methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, Requires: strPtr("/iam/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/iam", Label: "IAM Admin", Children: []discovery.PermissionNode{
					{Path: "/iam/*", Label: "Full IAM Admin"},
				}},
			}},
		},
		{
			id: "inventory",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "App Inventory", Version: "0.1.0",
				UIMode: "server-rendered",
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "Docked Apps", Path: "/", RequiredPermission: "/inventory/*", Order: 20, Icon: "boxes"},
				},
				Routes: []discovery.Route{
					{Path: "/*", Methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, Requires: strPtr("/inventory/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/inventory", Label: "App Inventory", Children: []discovery.PermissionNode{
					{Path: "/inventory/*", Label: "Manage Docked Apps"},
				}},
			}},
		},
		{
			id: "audit",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "Audit Log Viewer", Version: "0.1.0",
				UIMode: "server-rendered",
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "Audit Log", Path: "/", RequiredPermission: "/audit/*", Order: 30, Icon: "scroll-text"},
				},
				Routes: []discovery.Route{
					{Path: "/*", Methods: []string{"GET"}, Requires: strPtr("/audit/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/audit", Label: "Audit Log", Children: []discovery.PermissionNode{
					{Path: "/audit/*", Label: "View Audit Log"},
				}},
			}},
		},
		{
			id: "apidocs",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "API Docs", Version: "0.1.0",
				UIMode: "server-rendered",
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "API Docs", Path: "/", Order: 40, Icon: "file-code"},
				},
				Routes: []discovery.Route{
					{Path: "/*", Methods: []string{"GET"}, Requires: strPtr("/apidocs/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/apidocs", Label: "API Docs", Children: []discovery.PermissionNode{
					{Path: "/apidocs/*", Label: "View API Docs"},
				}},
			}},
		},
	}

	for _, d := range defs {
		docJSON, _ := json.Marshal(d.doc)
		permJSON, _ := json.Marshal(d.perm)
		existing, err := st.GetDockedApp(ctx, d.id)
		now := time.Now().UTC()
		if err == store.ErrNotFound {
			a := &store.DockedApp{
				ID: d.id, BaseURL: "core://" + d.id, DiscoveryPath: "/.well-known/gatedock",
				Core: true, Enabled: true, DiscoveryJSON: string(docJSON), PermissionsJSON: string(permJSON),
				Healthy: true, LastDiscoveryAt: &now,
			}
			if err := st.CreateDockedApp(ctx, a); err != nil {
				return nil, err
			}
			continue
		}
		if err != nil {
			return nil, err
		}
		existing.DiscoveryJSON = string(docJSON)
		existing.PermissionsJSON = string(permJSON)
		existing.Core = true
		existing.Healthy = true
		existing.LastDiscoveryAt = &now
		if err := st.UpdateDockedApp(ctx, existing); err != nil {
			return nil, err
		}
	}
	return handlers, nil
}

func strPtr(s string) *string { return &s }

func serveIAM(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/healthz") {
		w.Write([]byte("ok"))
		return
	}
	writeCorePage(w, "IAM Admin", "iam")
}

func serveInventory(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/healthz") {
		w.Write([]byte("ok"))
		return
	}
	writeCorePage(w, "App Inventory", "inventory")
}

func serveAudit(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/healthz") {
		w.Write([]byte("ok"))
		return
	}
	writeCorePage(w, "Audit Log", "audit")
}

func serveAPIDocs(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/healthz") {
		w.Write([]byte("ok"))
		return
	}
	writeCorePage(w, "API Docs", "apidocs")
}

func writeCorePage(w http.ResponseWriter, title, app string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	embedded := true
	_ = embedded
	html := `<!DOCTYPE html>
<html><head><meta charset="utf-8"/><meta name="viewport" content="width=device-width,initial-scale=1"/>
<title>` + title + `</title>
<style>
:root{--slate:#0F172A;--sky:#0EA5E9;--muted:#64748B;--line:#E2E8F0;--bg:#F8FAFC}
*{box-sizing:border-box}body{margin:0;font-family:ui-sans-serif,system-ui,sans-serif;color:var(--slate);background:var(--bg)}
header{display:none}.wrap{padding:1rem 1.25rem 2rem}h1{font-size:1.25rem;margin:0 0 1rem}
.tabs{display:flex;gap:.5rem;flex-wrap:wrap;margin-bottom:1rem}
.tabs button{border:1px solid var(--line);background:#fff;padding:.4rem .75rem;border-radius:6px;cursor:pointer;font-weight:600}
.tabs button.active{background:var(--slate);color:#fff;border-color:var(--slate)}
.panel{background:#fff;border:1px solid var(--line);border-radius:8px;padding:1rem}
table{width:100%;border-collapse:collapse;font-size:.875rem}th,td{text-align:left;padding:.5rem;border-bottom:1px solid var(--line)}
th{font-size:.75rem;text-transform:uppercase;letter-spacing:.04em;color:var(--muted)}
.muted{color:var(--muted)}.inherited{opacity:.55;font-style:italic}
.row{display:flex;gap:1rem;flex-wrap:wrap}.col{flex:1;min-width:240px}
.listbox{border:1px solid var(--line);border-radius:6px;min-height:180px;max-height:280px;overflow:auto}
.listbox div{padding:.4rem .6rem;cursor:pointer;border-bottom:1px solid #f1f5f9}
.listbox div:hover,.listbox div.sel{background:#e0f2fe}
input,select{padding:.45rem .6rem;border:1px solid var(--line);border-radius:6px;font:inherit}
button{font:inherit;font-size:.875rem;font-weight:600;padding:.45rem .75rem;border:1px solid var(--line);border-radius:6px;background:#fff;color:var(--slate);cursor:pointer}
button:hover{background:#f1f5f9;border-color:#cbd5e1}
button.primary{background:var(--sky);color:#fff;border-color:var(--sky)}
button.primary:hover{background:#0284c7;border-color:#0284c7;filter:none}
.toolbar{display:flex;gap:.5rem;flex-wrap:wrap;margin-bottom:.75rem;align-items:center}
.badge{display:inline-block;padding:.1rem .4rem;border-radius:4px;background:#e2e8f0;font-size:.75rem}
.ok{background:#dcfce7}.bad{background:#fee2e2}.warn{background:#fef9c3}
.tooltip{border-bottom:1px dotted var(--muted);cursor:help}
.method{font-family:ui-monospace,monospace;font-size:.75rem;font-weight:700;padding:.15rem .4rem;border-radius:4px;background:#e2e8f0}
.method.get{background:#dbeafe;color:#1e40af}.method.post{background:#dcfce7;color:#166534}
.method.put,.method.patch{background:#fef9c3;color:#854d0e}.method.delete{background:#fee2e2;color:#991b1b}
pre.try{background:#0f172a;color:#e2e8f0;padding:.75rem;border-radius:6px;overflow:auto;font-size:.8rem;max-height:220px;flex-basis:100%}
.op-row{display:flex;gap:.75rem;align-items:center;flex-wrap:wrap;margin:.35rem 0}
.op-path{font-family:ui-monospace,monospace;font-size:.875rem}
.try-form{flex-basis:100%;display:grid;gap:.5rem;padding:.75rem;border:1px solid var(--line);border-radius:6px;background:#f8fafc}
.try-form label{display:grid;gap:.2rem;font-size:.8rem;font-weight:600}
.try-form textarea{width:100%;min-height:4.5rem;font-family:ui-monospace,monospace;font-size:.8rem;padding:.45rem .6rem;border:1px solid var(--line);border-radius:6px}
.try-form .try-actions{display:flex;gap:.5rem}
</style></head><body>
<div class="wrap" id="app" data-app="` + app + `"></div>
<script>
const APP=document.getElementById('app').dataset.app;
const api=(p,opt)=>fetch(p,Object.assign({credentials:'same-origin',headers:{'Content-Type':'application/json'}},opt||{})).then(async r=>{if(!r.ok)throw new Error(await r.text());const t=await r.text();return t?JSON.parse(t):null});
function el(tag,attrs,kids){const e=document.createElement(tag);if(attrs)Object.entries(attrs).forEach(([k,v])=>{if(k==='className')e.className=v;else if(k.startsWith('on'))e.addEventListener(k.slice(2).toLowerCase(),v);else if(v!=null)e.setAttribute(k,v)});(kids||[]).forEach(c=>e.append(c&&c.nodeType?c:document.createTextNode(c??'')));return e}

async function renderIAM(root){
  root.append(el('h1',null,['Users & Permissions']));
  const tabs=el('div',{className:'tabs'});
  const panel=el('div',{className:'panel'});
  root.append(tabs,panel);
  const views=['Users','Groups','Roles','Grants','Who Has Permission','API Tokens'];
  let active=0;
  const set=async(i)=>{active=i;[...tabs.children].forEach((b,j)=>b.classList.toggle('active',j===i));panel.innerHTML='';await viewsRender[i](panel)};
  views.forEach((v,i)=>tabs.append(el('button',{onClick:()=>set(i)},[v])));
  const viewsRender=[
    async(p)=>{
      const users=await api('/api/admin/users');
      const table=el('table',null,[el('thead',null,[el('tr',null,['Username','Email','Name','Status'].map(h=>el('th',null,[h])))]),el('tbody')]);
      users.forEach(u=>{
        const tr=el('tr',{style:'cursor:pointer',onClick:async()=>{
          const grants=await api('/api/admin/users/'+u.id+'/grants');
          const detail=el('div',{className:'panel',style:'margin-top:1rem'});
          detail.append(el('h3',null,[u.username+' — effective grants']));
          const t2=el('table',null,[el('thead',null,[el('tr',null,['App','Category','Path','Source'].map(h=>el('th',null,[h])))]),el('tbody')]);
          grants.forEach(g=>{
            const src=g.inherited?el('span',{className:'inherited tooltip',title:'Inherited from '+g.inherited_from},[g.inherited_from||g.source_name]):el('span',null,['direct']);
            t2.querySelector('tbody').append(el('tr',{className:g.inherited?'inherited':''},[el('td',null,[g.app_id]),el('td',null,[g.category]),el('td',null,[g.path]),el('td',null,[src])]));
          });
          detail.append(t2);p.append(detail);
        }},[el('td',null,[u.username]),el('td',null,[u.email]),el('td',null,[u.display_name]),el('td',null,[u.disabled?'disabled':'active'])]);
        table.querySelector('tbody').append(tr);
      });
      p.append(el('p',{className:'muted'},['Click a user to see effective grants. Inherited grants are greyed with tooltips.']),table);
    },
    async(p)=>{
      const groups=await api('/api/admin/groups');
      p.append(el('table',null,[el('thead',null,[el('tr',null,['Name','Description'].map(h=>el('th',null,[h])))]),
        el('tbody',null,groups.map(g=>el('tr',null,[el('td',null,[g.Name||g.name]),el('td',null,[g.Description||g.description])])))]));
    },
    async(p)=>{
      const roles=await api('/api/admin/roles');
      p.append(el('table',null,[el('thead',null,[el('tr',null,['Name','Label','App','Preset'].map(h=>el('th',null,[h])))]),
        el('tbody',null,roles.map(r=>el('tr',null,[el('td',null,[r.Name||r.name]),el('td',null,[r.Label||r.label]),el('td',null,[r.AppID||r.app_id||'—']),el('td',null,[(r.IsPreset||r.is_preset)?'yes':'no'])])))]));
    },
    async(p)=>{
      const apps=await api('/api/admin/apps');
      const roles=await api('/api/admin/roles');
      const toolbar=el('div',{className:'toolbar'});
      const appSel=el('select',null,apps.map(a=>el('option',{value:a.ID||a.id},[a.ID||a.id])));
      const roleSel=el('select',null,roles.map(r=>el('option',{value:r.ID||r.id},[(r.Label||r.label||r.Name||r.name)])));
      const catSel=el('select',null,[el('option',{value:'Routes'},['Routes'])]);
      toolbar.append(el('label',null,['App ']),appSel,el('label',null,[' Role ']),roleSel,el('label',null,[' Category ']),catSel);
      const row=el('div',{className:'row'});
      const avail=el('div',{className:'listbox'});
      const granted=el('div',{className:'listbox'});
      const mid=el('div',{style:'display:flex;flex-direction:column;gap:.5rem;justify-content:center'},[
        el('button',{className:'primary',onClick:async()=>{
          const sel=[...avail.querySelectorAll('.sel')];
          for(const n of sel){await api('/api/admin/grants',{method:'POST',body:JSON.stringify({principal_type:'role',principal_id:roleSel.value,app_id:appSel.value,category:catSel.value,path:n.dataset.path})});}
          await refresh();
        }},['Grant →']),
        el('button',{onClick:async()=>{
          const sel=[...granted.querySelectorAll('.sel:not(.inherited)')];
          for(const n of sel){if(n.dataset.gid)await api('/api/admin/grants?id='+encodeURIComponent(n.dataset.gid),{method:'DELETE'});}
          await refresh();
        }},['← Revoke'])
      ]);
      row.append(el('div',{className:'col'},[el('h3',null,['Available']),avail]),mid,el('div',{className:'col'},[el('h3',null,['Granted']),granted]));
      p.append(el('p',{className:'muted'},['Dual-listbox permission assignment by category. Inherited grants appear greyed.']),toolbar,row);
      async function refresh(){
        avail.innerHTML='';granted.innerHTML='';
        let catalog={categories:[]};
        try{catalog=await api('/api/admin/permissions/'+appSel.value)}catch(e){}
        catSel.innerHTML='';
        (catalog.categories||[{category:'Routes',children:[{path:'/*',label:'All routes'}]}]).forEach(c=>{
          catSel.append(el('option',{value:c.category},[c.category]));
        });
        const cat=(catalog.categories||[]).find(c=>c.category===catSel.value)||{children:[{path:'/*',label:'All'}]};
        const nodes=cat.children||[];
        const grants=await api('/api/admin/grants?principal_type=role&principal_id='+roleSel.value+'&app_id='+appSel.value+'&category='+encodeURIComponent(catSel.value));
        const grantedPaths=new Set(grants.map(g=>g.Path||g.path));
        nodes.forEach(n=>{
          if(grantedPaths.has(n.path))return;
          const d=el('div',{dataset:{path:n.path},onClick:(e)=>d.classList.toggle('sel')},[n.label+' ('+n.path+')']);
          avail.append(d);
        });
        grants.forEach(g=>{
          const path=g.Path||g.path; const gid=g.ID||g.id;
          const d=el('div',{dataset:{path,gid},onClick:()=>d.classList.toggle('sel')},[path]);
          granted.append(d);
        });
      }
      appSel.onchange=refresh;roleSel.onchange=refresh;catSel.onchange=refresh;
      await refresh();
    },
    async(p)=>{
      const toolbar=el('div',{className:'toolbar'});
      const app=el('input',{placeholder:'app id',value:'calc-api'});
      const cat=el('input',{placeholder:'category',value:'Routes'});
      const path=el('input',{placeholder:'path',value:'/*'});
      const btn=el('button',{className:'primary',onClick:async()=>{
        const res=await api('/api/admin/who?app='+encodeURIComponent(app.value)+'&category='+encodeURIComponent(cat.value)+'&path='+encodeURIComponent(path.value));
        out.innerHTML='';
        const t=el('table',null,[el('thead',null,[el('tr',null,['User','Via','Grant path'].map(h=>el('th',null,[h])))]),el('tbody')]);
        (res||[]).forEach(r=>t.querySelector('tbody').append(el('tr',null,[el('td',null,[r.username]),el('td',null,[r.via]),el('td',null,[r.grant_path])])));
        out.append(t);
      }},['Lookup']);
      toolbar.append(app,cat,path,btn);
      const out=el('div');
      p.append(el('h3',null,['Who Has Permission']),toolbar,out);
    },
    async(p)=>{
      const tokens=await api('/api/admin/tokens?owner_type=user');
      const create=el('button',{className:'primary',onClick:async()=>{
        const name=prompt('Token name','demo-pat');
        if(!name)return;
        const scopes=[{app_id:'calc-api',category:'Routes',path:'/api/*'}];
        const res=await api('/api/admin/tokens',{method:'POST',body:JSON.stringify({name,owner_type:'user',scopes,expires_in_days:90})});
        alert('Token (shown once):\n'+res.token);
        location.reload();
      }},['Create PAT']);
      p.append(create,el('table',{style:'margin-top:1rem'},[el('thead',null,[el('tr',null,['Name','Prefix','Created','Actions'].map(h=>el('th',null,[h])))]),
        el('tbody',null,(tokens||[]).map(t=>el('tr',null,[el('td',null,[t.Name||t.name]),el('td',null,[t.Prefix||t.prefix]),el('td',null,[String(t.CreatedAt||t.created_at||'')]),
          el('td',null,[el('button',{onClick:async()=>{await api('/api/admin/tokens/'+(t.ID||t.id),{method:'DELETE'});location.reload()}},['Revoke'])])])))]));
    }
  ];
  await set(0);
}

async function renderInventory(root){
  root.append(el('h1',null,['Docked Apps']));
  const toolbar=el('div',{className:'toolbar'});
  const refreshAll=el('button',{className:'primary',onClick:async()=>{
    const apps=await api('/api/admin/apps');
    for(const a of apps){try{await api('/api/admin/apps/'+(a.ID||a.id)+'/refresh',{method:'POST'})}catch(e){}}
    location.reload();
  }},['Refresh Discovery']);
  const add=el('button',{className:'secondary',onClick:async()=>{
    const id=prompt('Instance id (slug)','calc-react');
    const base=prompt('Base URL','http://localhost:8091');
    const nav=prompt('Optional nav_prefix','');
    if(!id||!base)return;
    await api('/api/admin/apps',{method:'POST',body:JSON.stringify({id,base_url:base,nav_prefix:nav||''})});
    location.reload();
  }},['Add Docked App']);
  toolbar.append(refreshAll,add);
  root.append(toolbar);
  const apps=await api('/api/admin/apps');
  const table=el('table',null,[el('thead',null,[el('tr',null,['ID','Name','UI Mode','Health','Stale','Core','Actions'].map(h=>el('th',null,[h])))]),el('tbody')]);
  for(const a of apps){
    let name=a.ID||a.id, mode='—';
    try{const d=JSON.parse(a.DiscoveryJSON||a.discovery_json||'{}');name=d.name||name;mode=d.uiMode||'—'}catch(e){}
    const healthy=a.Healthy||a.healthy; const stale=a.Stale||a.stale; const core=a.Core||a.core;
    const tr=el('tr',null,[
      el('td',null,[a.ID||a.id]),el('td',null,[name]),el('td',null,[mode]),
      el('td',null,[el('span',{className:'badge '+(healthy?'ok':'bad')},[healthy?'healthy':'down'])]),
      el('td',null,[el('span',{className:'badge '+(stale?'warn':'ok')},[stale?'stale':'fresh'])]),
      el('td',null,[core?'yes':'no']),
      el('td',null,[el('button',{onClick:async()=>{await api('/api/admin/apps/'+(a.ID||a.id)+'/refresh',{method:'POST'});location.reload()}},['Refresh']),
        core?null:el('button',{onClick:async()=>{if(confirm('Remove?')){await api('/api/admin/apps/'+(a.ID||a.id),{method:'DELETE'});location.reload()}}},['Remove'])])
    ]);
    table.querySelector('tbody').append(tr);
  }
  root.append(table);
}

async function renderAudit(root){
  root.append(el('h1',null,['Audit Log']));
  const toolbar=el('div',{className:'toolbar'});
  const user=el('input',{placeholder:'user id'});
  const app=el('input',{placeholder:'app id'});
  const decision=el('select',null,[el('option',{value:''},['any decision']),el('option',{value:'allow'},['allow']),el('option',{value:'deny'},['deny'])]);
  const path=el('input',{placeholder:'path contains'});
  const note=el('input',{placeholder:'audit note contains'});
  const out=el('div');
  const run=async()=>{
    const q=new URLSearchParams();
    if(user.value)q.set('user_id',user.value);if(app.value)q.set('app_id',app.value);
    if(decision.value)q.set('decision',decision.value);if(path.value)q.set('path',path.value);if(note.value)q.set('audit_note',note.value);
    const events=await api('/api/admin/audit?'+q.toString());
    out.innerHTML='';
    const t=el('table',null,[el('thead',null,[el('tr',null,['Time','Type','User','App','Method','Path','Status','Decision','Deny','Note'].map(h=>el('th',null,[h])))]),el('tbody')]);
    (events||[]).forEach(e=>{
      t.querySelector('tbody').append(el('tr',null,[
        el('td',null,[String(e.Timestamp||e.timestamp||'')]),
        el('td',null,[e.EventType||e.event_type||'']),
        el('td',null,[e.ActorUsername||e.actor_username||'']),
        el('td',null,[e.AppID||e.app_id||'']),
        el('td',null,[e.Method||e.method||'']),
        el('td',null,[e.Path||e.path||'']),
        el('td',null,[String(e.Status||e.status||'')]),
        el('td',null,[e.Decision||e.decision||'']),
        el('td',null,[e.DenyReason||e.deny_reason||'']),
        el('td',null,[e.AuditNote||e.audit_note||'']),
      ]));
    });
    out.append(t);
  };
  toolbar.append(user,app,decision,path,note,el('button',{className:'primary',onClick:run},['Filter']));
  root.append(toolbar,out);
  await run();
}

function schemaType(schema){return (schema&&schema.type)||'string'}
function isPrimitiveSchema(schema){const t=schemaType(schema);return t==='string'||t==='number'||t==='integer'||t==='boolean'}
function jsonBodySchema(op){
  const rb=op&&op.requestBody; if(!rb||!rb.content)return null;
  const c=rb.content['application/json']||rb.content['application/*+json'];
  return (c&&c.schema)||null;
}
function primitiveObjectProps(schema){
  if(!schema||schemaType(schema)!=='object'||!schema.properties)return null;
  const keys=Object.keys(schema.properties);
  if(!keys.length)return null;
  for(const k of keys){if(!isPrimitiveSchema(schema.properties[k]))return null}
  return keys;
}
function opParameters(pathItem,op){
  return [].concat((pathItem&&pathItem.parameters)||[],(op&&op.parameters)||[]);
}
function findSpecOp(spec,path,method){
  const item=spec&&spec.paths&&spec.paths[path];
  if(!item)return {pathItem:null,op:null};
  return {pathItem:item,op:item[String(method||'GET').toLowerCase()]||null};
}
function fieldValue(input,schema){
  if(schemaType(schema)==='boolean')return !!input.checked;
  const raw=input.value;
  if(raw===''||raw==null)return undefined;
  if(schemaType(schema)==='number'||schemaType(schema)==='integer'){const n=Number(raw);return Number.isFinite(n)?n:raw}
  return raw;
}
function makeField(name,schema,required){
  const t=schemaType(schema);
  const input=t==='boolean'?el('input',{type:'checkbox'}):el('input',{type:(t==='number'||t==='integer')?'number':'text',step:t==='integer'?'1':'any'});
  input.dataset.field=name;
  if(schema&&schema.default!=null){if(t==='boolean')input.checked=!!schema.default;else input.value=String(schema.default)}
  const label=el('label',null,[name+(required?' *':'')+' ('+t+')',input]);
  return label;
}

async function renderAPIDocs(root){
  root.append(el('h1',null,['API Docs']));
  root.append(el('p',{className:'muted'},['Docked App APIs you can call through the Gateway. Specs are filtered to routes your Routes grants allow. Mint a PAT under Users & Permissions → API Tokens to call them from scripts.']));
  const panel=el('div',{className:'panel'});
  root.append(panel);
  let catalog;
  try{catalog=await api('/api/openapi')}catch(e){panel.append(el('p',{className:'muted'},['Failed to load catalog: '+e.message]));return}
  const apps=catalog&&catalog.apps||[];
  if(!apps.length){panel.append(el('p',{className:'muted'},['No OpenAPI docs available for your permissions. Docked Apps advertise openapi_url via App Discovery.']));return}
  for(const app of apps){
    const block=el('div',{style:'margin-bottom:1.5rem'});
    block.append(el('h2',{style:'font-size:1.05rem;margin:0 0 .35rem'},[app.name||app.id]));
    const meta=el('div',{className:'toolbar'});
    meta.append(el('span',{className:'badge'},[app.id]));
    if(app.version)meta.append(el('span',{className:'muted'},['v'+app.version]));
    meta.append(el('a',{href:app.spec_url,target:'_blank',rel:'noopener'},['Raw OpenAPI']));
    block.append(meta);
    let spec=null;
    try{spec=await api(app.spec_url)}catch(e){spec=null}
    for(const op of (app.operations||[])){
      const row=el('div',{className:'op-row'});
      row.append(el('span',{className:'method '+(op.method||'').toLowerCase()},[op.method||'?']));
      row.append(el('span',{className:'op-path'},[op.gateway_path||op.path]));
      if(op.summary)row.append(el('span',{className:'muted'},[op.summary]));
      const found=findSpecOp(spec,op.path,op.method);
      const tryBtn=el('button',{onClick:()=>{
        let form=row.querySelector('.try-form');
        if(form){form.remove();return}
        form=el('div',{className:'try-form'});
        const params=opParameters(found.pathItem,found.op).filter(p=>p&&(p.in==='query'||p.in==='path')&&isPrimitiveSchema(p.schema||{type:'string'}));
        params.forEach(p=>form.append(makeField(p.name,p.schema||{type:'string'},!!p.required)));
        const bodySchema=jsonBodySchema(found.op);
        const bodyKeys=primitiveObjectProps(bodySchema);
        let bodyArea=null;
        if(bodyKeys){
          bodyKeys.forEach(k=>form.append(makeField(k,bodySchema.properties[k],(bodySchema.required||[]).indexOf(k)>=0)));
        }else if(bodySchema||((op.method||'').toUpperCase()!=='GET'&&(op.method||'').toUpperCase()!=='HEAD'&&(op.method||'').toUpperCase()!=='DELETE')){
          bodyArea=el('textarea',{placeholder:'JSON body'});
          bodyArea.value=bodySchema&&schemaType(bodySchema)==='object'?'{}':'';
          form.append(el('label',null,['JSON body',bodyArea]));
        }
        const out=row.querySelector('pre.try')||el('pre',{className:'try'});
        const send=el('button',{className:'primary',onClick:async()=>{
          if(!row.contains(out))row.append(out);
          out.textContent='…';
          try{
            const method=(op.method||'GET').toUpperCase();
            const init={method,credentials:'same-origin',headers:{Accept:'application/json'}};
            let url=op.gateway_path||op.path;
            const q=new URLSearchParams();
            params.forEach(p=>{
              const input=form.querySelector('[data-field="'+p.name+'"]');
              if(!input)return;
              const val=fieldValue(input,p.schema||{type:'string'});
              if(val===undefined)return;
              if(p.in==='path')url=url.replace('{'+p.name+'}',encodeURIComponent(String(val)));
              else q.set(p.name,String(val));
            });
            const qs=q.toString(); if(qs)url+=(url.indexOf('?')>=0?'&':'?')+qs;
            if(bodyKeys){
              const obj={};
              bodyKeys.forEach(k=>{
                const input=form.querySelector('[data-field="'+k+'"]');
                const val=fieldValue(input,bodySchema.properties[k]);
                if(val!==undefined)obj[k]=val;
              });
              init.headers['Content-Type']='application/json';
              init.body=JSON.stringify(obj);
            }else if(bodyArea){
              init.headers['Content-Type']='application/json';
              init.body=bodyArea.value||'{}';
            }
            const res=await fetch(url,init);
            const text=await res.text();
            out.textContent=res.status+' '+res.statusText+'\n'+text;
          }catch(err){out.textContent=String(err)}
        }},['Send']);
        form.append(el('div',{className:'try-actions'},[send]));
        row.append(form);
      }},['Try it']);
      row.append(tryBtn);
      block.append(row);
    }
    panel.append(block);
  }
}

(async()=>{
  const root=document.getElementById('app');
  if(APP==='iam')await renderIAM(root);
  else if(APP==='inventory')await renderInventory(root);
  else if(APP==='apidocs')await renderAPIDocs(root);
  else await renderAudit(root);
})();
</script></body></html>`
	_, _ = w.Write([]byte(html))
}
