const words={"es":{"home":"Inicio","files":"Recuperar archivos","partitions":"Recuperar particiones","repair":"Reparar","photos":"Fotos","video":"Video","audio":"Audio","other":"Otros","detect":"Buscar particiones","preview":"Previsualizar archivos","diagnose":"Diagnosticar la unidad","copy":"Reparar una copia","language":"Idioma","later":"Próximamente","select":"Elige una imagen de disco","scan":"Buscar fotos","fileHelp":"JPEG · Imagen de disco de hasta 64 MiB. No conecta ni modifica unidades.","save":"Descargar ZIP","ready":"Fotos encontradas: ","working":"Buscando fotos…","none":"No se encontraron JPEG completos.","err":"No se pudo leer la imagen. Revisa el archivo e inténtalo otra vez.","size":"Elige un archivo de entre 1 byte y 64 MiB.","planned":"Esta opción aún no está activa en el prototipo.","back":"Volver"},"en":{"home":"Home","files":"Recover files","partitions":"Recover partitions","repair":"Repair","photos":"Photos","video":"Video","audio":"Audio","other":"Other files","detect":"Find partitions","preview":"Preview files","diagnose":"Diagnose a drive","copy":"Repair a copy","language":"Language","later":"Coming soon","select":"Choose a disk image","scan":"Find photos","fileHelp":"JPEG · Disk image up to 64 MiB. Does not access or change drives.","save":"Download ZIP","ready":"Photos found: ","working":"Finding photos…","none":"No complete JPEGs were found.","err":"Could not read the disk image. Check the file and try again.","size":"Choose a file between 1 byte and 64 MiB.","planned":"This option is not active in the prototype yet.","back":"Back"},"zh-CN":{"home":"首页","files":"恢复文件","partitions":"恢复分区","repair":"修复","photos":"照片","video":"视频","audio":"音频","other":"其他文件","detect":"查找分区","preview":"预览文件","diagnose":"诊断存储设备","copy":"修复副本","language":"语言","later":"即将推出","select":"选择磁盘镜像","scan":"查找照片","fileHelp":"JPEG · 支持最大 64 MiB 的磁盘镜像。不访问或修改存储设备。","save":"下载 ZIP","ready":"找到照片：","working":"正在查找照片…","none":"未找到完整的 JPEG 照片。","err":"无法读取磁盘镜像。请检查文件后重试。","size":"请选择大小在 1 字节到 64 MiB 之间的文件。","planned":"此功能尚未在原型中启用。","back":"返回"}};
const main=document.querySelector("#main"), select=document.querySelector("#lang");
const sdWords={
"es":{"drive":"Elige la unidad","emptyDrive":"No se detectaron unidades extraíbles. Conecta la SD y actualiza.","pickDrive":"Selecciona una unidad","refresh":"Actualizar","driveHint":"Solo lectura. Los resultados pueden incluir fotos que todavía estaban en la tarjeta.","imageMode":"Probar con una imagen de disco","restore":"Restaurar en el PC","cancel":"Cancelar","foundDrive":"Fotos JPEG encontradas: ","saved":"Guardadas en: ","busy":"Ya hay un escaneo en curso.","scanningDrive":"Buscando fotos en la unidad…","savingDrive":"Guardando las fotos…","admin":"Windows no autorizó la lectura de la unidad. Cierra Rescate Media y ábrelo como administrador.","sourceError":"La unidad no está disponible o Windows no permitió leerla. Revisa el lector y actualiza.","destinationError":"No pude verificar que la carpeta del PC esté en otro disco. No guardé en la unidad de origen.","spaceError":"No hay espacio suficiente en el disco de destino.","saveError":"No se guardaron todas las fotos. Revisa la carpeta si aparece abajo.","accessError":"No se pudo conectar con la sesión local. Cierra y vuelve a abrir Rescate Media.","partial":"El lector devolvió un error. El escaneo quedó incompleto.","limit":"Se alcanzó el límite de este prototipo. El escaneo quedó incompleto.","cancelled":"Escaneo cancelado.","notReady":"Todavía no hay resultados para restaurar."},
"en":{"drive":"Choose a drive","emptyDrive":"No removable drives detected. Insert the SD card and refresh.","pickDrive":"Select a drive","refresh":"Refresh","driveHint":"Read-only. Results may include photos that were still on the card.","imageMode":"Try a disk image","restore":"Restore to this PC","cancel":"Cancel","foundDrive":"JPEG photos found: ","saved":"Saved to: ","busy":"A scan is already running.","scanningDrive":"Finding photos on the drive…","savingDrive":"Saving photos…","admin":"Windows denied access. Close Rescate Media and run it as administrator.","sourceError":"The drive is unavailable or Windows would not let us read it. Check the reader and refresh.","destinationError":"Could not verify a separate destination disk. Nothing was saved to the source drive.","spaceError":"There is insufficient space on the destination disk.","saveError":"Not all photos were saved. Check the folder if shown below.","accessError":"Could not connect to the local session. Close and reopen Rescate Media.","partial":"The card reader returned an error. The scan was incomplete.","limit":"The prototype limit was reached. The scan was incomplete.","cancelled":"Scan cancelled.","notReady":"No results are ready to restore yet."},
"zh-CN":{"drive":"选择存储设备","emptyDrive":"未检测到可移动存储设备。插入 SD 卡后刷新。","pickDrive":"选择一个驱动器","refresh":"刷新","driveHint":"仅只读扫描。结果可能包含卡上仍存在的照片。","imageMode":"使用磁盘镜像试用","restore":"恢复到此电脑","cancel":"取消","foundDrive":"找到 JPEG 照片：","saved":"保存位置：","busy":"正在扫描，请稍候。","scanningDrive":"正在搜索照片…","savingDrive":"正在保存照片…","admin":"Windows 拒绝读取。请关闭应用并以管理员身份运行。","sourceError":"存储设备不可用或无法读取。请检查读卡器后刷新。","destinationError":"无法确认目标是另一块磁盘。未向源磁盘写入内容。","spaceError":"目标磁盘空间不足。","saveError":"未保存全部照片。如显示文件夹，请查看该文件夹。","accessError":"无法连接本地程序。请关闭应用后重新打开。","partial":"读卡器报告错误。扫描未完成。","limit":"已达到原型限制。扫描未完成。","cancelled":"扫描已取消。","notReady":"暂无可恢复的结果。"}
};
for(const key of Object.keys(sdWords))Object.assign(words[key],sdWords[key]);
const token=document.querySelector('meta[name="local-token"]').content;
Object.assign(words.es,{demo:"Probar con archivo de ejemplo",fileHelp:"Selecciona un archivo .img, .dd, .raw o .bin de hasta 64 MiB. No puedes seleccionar una unidad física en esta versión.",readErr:"Windows o el navegador no pudieron abrir ese archivo. Cópialo al Escritorio, selecciónalo otra vez o prueba el ejemplo integrado.",demoErr:"No se pudo cargar el ejemplo. Deja abierta la ventana de Rescate Media y vuelve a abrir su dirección local.",scanErr:"No se pudo analizar el archivo. Prueba el ejemplo integrado para comparar."});
Object.assign(words.en,{demo:"Try the built-in sample",fileHelp:"Choose an .img, .dd, .raw or .bin file up to 64 MiB. Physical drives cannot be selected in this version.",readErr:"Windows or the browser could not open the file. Copy it to your Desktop and select it again, or try the built-in sample.",demoErr:"The sample could not load. Keep Rescate Media running and reopen its local address.",scanErr:"The file could not be analyzed. Try the built-in sample to compare."});
Object.assign(words["zh-CN"],{demo:"试用内置示例",fileHelp:"请选择不超过 64 MiB 的 .img、.dd、.raw 或 .bin 文件。本版本不能选择物理存储设备。",readErr:"Windows 或浏览器无法打开文件。请将文件复制到桌面后重新选择，或试用内置示例。",demoErr:"无法加载示例。请保持应用运行并重新打开本地地址。",scanErr:"无法分析该文件。请试用内置示例进行比较。"});
const cards={
 files:'<rect class="pane" x="39" y="29" width="107" height="77" rx="11" transform="rotate(-12 92 65)"/><rect class="pane" x="66" y="36" width="116" height="78" rx="11" transform="rotate(8 124 75)"/><path class="line" d="m81 93 26-23 16 12 12-10 27 32"/><circle class="pane" cx="146" cy="60" r="7"/>',
 partitions:'<rect class="pane" x="43" y="31" width="135" height="85" rx="15"/><path class="line" d="M58 96h105"/><rect class="pane" x="58" y="51" width="37" height="31" rx="6"/><rect class="pane" x="102" y="51" width="23" height="31" rx="6"/><rect class="pane" x="132" y="51" width="31" height="31" rx="6"/><path class="line" d="M150 104h12"/>',
 repair:'<path class="pane" d="M110 27c17 12 37 16 54 19v29c0 24-24 44-54 56-30-12-54-32-54-56V46c17-3 37-7 54-19Z"/><path class="line" d="M68 80h23l10-17 12 34 10-18h29"/>',
 photos:'<rect class="pane" x="53" y="35" width="114" height="79" rx="12"/><path class="line" d="m63 100 29-26 16 12 17-16 32 30"/><circle class="pane" cx="137" cy="57" r="7"/>',
 video:'<rect class="pane" x="53" y="35" width="114" height="79" rx="12"/><path class="line" d="m100 60 29 15-29 15Z"/>',
 audio:'<path class="line" d="M62 71v10m16-23v36m16-50v64m16-51v37m16-52v67m16-49v31m16-22v13"/>',
 other:'<path class="pane" d="M52 50h45l14 13h57v43H52Z"/><path class="line" d="M151 80h-34m23-9 11 9-11 9"/>'
};
let lang="es";
try{const s=localStorage.getItem("rescate-language");if(Object.hasOwn(words,s))lang=s}catch{}
let page="home", parent="home", file=null, result=null, working=false, task=0, scanner=null;
let drives=[],driveID="",driveState={state:"idle"},driveIssue="",drivePending=false,drivePoll=null;
const t=(key)=>words[lang][key];
const paths={home:["files","partitions","repair"],files:["photos","video","audio","other"],partitions:["detect","preview"],repair:["diagnose","copy"]};
const groups={files:"violet",partitions:"blue",repair:"rose",photos:"violet",video:"blue",audio:"rose",other:"violet"};
function go(target){if(scanner){scanner.terminate();scanner=null}if(result?.url)URL.revokeObjectURL(result.url);task++;working=false;result=null;file=null;if(target!=="home")parent=page;page=target;render(true)}
function back(){go(page==="photos"?"files":Object.hasOwn(paths,page)?"home":parent)}
function tile(k){
 const fallback=(page==="repair"?"repair":"partitions");
 return '<button type="button" data-nav="'+k+'" class="card '+(groups[k]||groups[fallback])+'"><svg class="art" viewBox="0 0 220 150" aria-hidden="true">'+(cards[k]||cards[fallback])+'</svg><span class="title">'+t(k)+(page!=="home"&&k!=="photos"?'<small>'+t("later")+'</small>':'')+'</span></button>'
}
function update(){
 const run=main.querySelector("#scan");if(!run)return;
 run.disabled=working||!file;main.querySelector("#demo").disabled=working;
 const msg=main.querySelector("#status"), dl=main.querySelector("#download");
 msg.textContent=working?t("working"):result?t(result.key)+(result.count??""):"";
 dl.hidden=!result?.url;if(result?.url)dl.href=result.url;else dl.removeAttribute("href");
}
function render(focus=false){
 select.value=lang;select.setAttribute("aria-label",t("language"));document.documentElement.lang=lang;
 const old=main.querySelector("#disk"), advanced=main.querySelector("#image-advanced")?.open;
 const title=page==="home"?"Rescate Media":t(page), items=paths[page];
 let content="";
 if(items)content='<div class="grid '+({2:"two",4:"four"}[items.length]||"")+'">'+items.map(tile).join("")+'</div>';
 else if(page==="photos"){
  content='<div class="panel drive-panel"><label for="drive">'+t("drive")+'</label><div class="drive-row"><select id="drive"></select><button id="refresh" type="button" class="back">'+t("refresh")+'</button></div><p>'+t("driveHint")+'</p><div class="drive-row"><button id="drive-scan" class="primary" type="button">'+t("scan")+'</button><button id="drive-cancel" class="back" type="button" hidden>'+t("cancel")+'</button></div><progress id="drive-progress" hidden></progress><p id="drive-status" role="status"></p><button id="drive-restore" class="primary" type="button" hidden>'+t("restore")+'</button><p id="drive-path" hidden></p></div><details class="advanced" id="image-advanced"><summary>'+t("imageMode")+'</summary>'+'<div class="panel"><label for="disk">'+t("select")+'</label><input type="file" id="disk" accept=".img,.dd,.raw,.bin,application/octet-stream"><p>'+t("fileHelp")+'</p><button class="primary" id="scan" type="button">'+t("scan")+'</button><button class="back demo" id="demo" type="button">'+t("demo")+'</button><p id="status" role="status"></p><a class="download" id="download" download="Rescate_Media_fotos.zip" hidden>'+t("save")+'</a></div>'+ '</details>';
 }
 else content='<div class="panel"><p>'+t("planned")+'</p></div>';
 main.innerHTML='<section class="'+(page==="home"?"screen":"screen inner")+'">'+(page==="home"?"":'<button class="back" id="back" type="button">'+t("back")+'</button>')+'<h1 tabindex="-1">'+title+'</h1>'+content+'</section>';
 main.querySelector("#back")?.addEventListener("click",back);
 for(const button of main.querySelectorAll("[data-nav]"))button.addEventListener("click",()=>go(button.dataset.nav));
 if(page==="photos"){
  let input=main.querySelector("#disk");
  if(old){input.replaceWith(old);input=old}
  input.onchange=()=>{if(scanner){scanner.terminate();scanner=null}task++;working=false;if(result?.url)URL.revokeObjectURL(result.url);result=null;file=input.files[0]||null;update()};
  main.querySelector("#scan").onclick=()=>recover(false);
  main.querySelector("#demo").onclick=()=>recover(true);
  main.querySelector("#image-advanced").open=!!advanced;
  setupDrive();
  update()
 }
 if(focus)main.querySelector("h1").focus();
}
async function recover(demo){
 if(working||(!demo&&!file))return;
 if(result?.url)URL.revokeObjectURL(result.url);
 if(!demo&&(file.size===0||file.size>64*1024*1024)){result={key:"size"};update();return}
 const current=++task,input=file;working=true;result=null;update();
 let phase=demo?"demoErr":"readErr";
 const fail=key=>{if(current!==task)return;working=false;result={key};update()};
 try{
  let data;
  if(demo){const r=await fetch("/demo.img");if(!r.ok)throw Error("demo");data=await r.arrayBuffer()}
  else data=await input.arrayBuffer();
  if(current!==task)return;
  phase="scanErr";
  const w=scanner=new Worker("/scan.js");
  w.onmessage=({data:r})=>{w.terminate();if(current!==task)return;scanner=null;
   if(r.error){fail(r.error);return}
   working=false;result=r.count?{key:"ready",count:r.count,url:URL.createObjectURL(r.blob)}:{key:"none"};update()};
  w.onerror=()=>{w.terminate();if(current===task)scanner=null;fail("scanErr")};
  w.postMessage(data,[data]);
 }catch{fail(phase)}
}
async function sdRequest(action,body){
 const init={headers:{"X-Local-Token":token}};
 if(body!==undefined){init.method="POST";init.headers["Content-Type"]="application/json";init.body=JSON.stringify(body)}
 const res=await fetch("/sd/"+action,init), out=await res.json();
 if(!res.ok)throw Error(out.message||"accessError");
 return out;
}
function updateDrive(){
 const el=main.querySelector("#drive");if(!el)return;
 const active=drivePending||driveState.state==="running"||driveState.state==="saving";
 el.replaceChildren(new Option(t(drives.length?"pickDrive":"emptyDrive"),""));
 for(const d of drives){
  const label=d.id+": "+(d.label||"")+" · "+new Intl.NumberFormat(lang,{maximumFractionDigits:1}).format(d.bytes/1e9)+" GB";
  el.add(new Option(label,d.id));
 }
 el.value=driveID;el.disabled=active;
 main.querySelector("#refresh").disabled=active;
 main.querySelector("#drive-scan").disabled=active||!driveID;
 main.querySelector("#drive-cancel").hidden=driveState.state!=="running";
 const bar=main.querySelector("#drive-progress");
 bar.hidden=driveState.state!=="running";
 if(driveState.total>0){bar.max=driveState.total;bar.value=driveState.scanned}else bar.removeAttribute("value");
 const warning=driveIssue||driveState.message;
 let message=driveState.state==="running"?t("scanningDrive"):driveState.state==="saving"?t("savingDrive"):"";
 if(driveState.state==="done")message=t("foundDrive")+driveState.count;
 if(warning)message+=(message?" ":"")+(t(warning)||t("sourceError"));
 main.querySelector("#drive-status").textContent=message;
 const target=main.querySelector("#drive-path");
 target.hidden=!driveState.path;
 target.textContent=driveState.path?(driveState.message==="saveError"?"":t("saved"))+driveState.path:"";
 const restore=main.querySelector("#drive-restore");
 restore.hidden=driveState.state!=="done"||!driveState.count||!!driveState.path;restore.disabled=active;
}
async function refreshDrives(){
 try{drives=await sdRequest("list");if(!drives.some(d=>d.id===driveID))driveID="";driveIssue="";updateDrive()}
 catch{driveIssue="accessError";updateDrive()}
}
async function pollDrive(){
 clearTimeout(drivePoll);
 try{
  driveState=await sdRequest("status");updateDrive();
  if(driveState.state==="running")drivePoll=setTimeout(pollDrive,500)
 }catch{driveState={state:"error",message:"accessError"};updateDrive()}
}
async function driveAction(action,body){
 if(drivePending)return;
 drivePending=true;driveIssue="";updateDrive();
 try{driveState=await sdRequest(action,body);if(driveState.state==="running")pollDrive()}
 catch(e){driveIssue=e.message}
 finally{drivePending=false;updateDrive()}
}
function setupDrive(){
 const drive=main.querySelector("#drive");
 drive.onchange=()=>{driveID=drive.value;driveIssue="";updateDrive()};
 main.querySelector("#refresh").onclick=refreshDrives;
 main.querySelector("#drive-scan").onclick=()=>{if(driveID)driveAction("start",{id:driveID})};
 main.querySelector("#drive-cancel").onclick=()=>driveAction("cancel",{});
 main.querySelector("#drive-restore").onclick=()=>driveAction("restore",{});
 updateDrive();refreshDrives();
}
select.onchange=()=>{lang=select.value;try{localStorage.setItem("rescate-language",lang)}catch{}render()};
document.querySelector("#brand").onclick=()=>{if(page!=="home")go("home")};
render();
