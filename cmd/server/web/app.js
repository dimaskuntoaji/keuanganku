const $ = (id) => document.getElementById(id);
const money = n => new Intl.NumberFormat('id-ID',{style:'currency',currency:'IDR',maximumFractionDigits:0}).format(Number(n)||0);
const dateText = s => { if(!s)return '-'; const d=new Date(s+'T00:00:00'); return d.toLocaleDateString('id-ID',{day:'2-digit',month:'short',year:'numeric'}); };
let categories=[], transactions=[], cashChart, donutChart, reportChart, toastTimer;
const today = new Date(); $('today').textContent=today.toLocaleDateString('id-ID',{weekday:'long',day:'numeric',month:'long',year:'numeric'});
const dateISO = d => `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')}`;
const monthStart = dateISO(new Date(today.getFullYear(),today.getMonth(),1));
const monthEnd = dateISO(new Date(today.getFullYear(),today.getMonth()+1,0));
async function api(url, options={}) {
  const res=await fetch(url,{headers:{'Content-Type':'application/json'},...options});
  const data=await res.json().catch(()=>({}));
  if(!res.ok) throw new Error(data.error||'Terjadi kesalahan');
  return data;
}
function toast(msg){const el=$('toast');el.textContent=msg;el.classList.add('show');clearTimeout(toastTimer);toastTimer=setTimeout(()=>el.classList.remove('show'),2600);}
function showModal(id){$(id).classList.add('show');}
function closeModal(id){$(id).classList.remove('show');}
document.querySelectorAll('[data-close]').forEach(b=>b.addEventListener('click',()=>closeModal(b.dataset.close)));
document.querySelectorAll('.modal-backdrop').forEach(m=>m.addEventListener('click',e=>{if(e.target===m)m.classList.remove('show');}));
function switchPage(page){
  document.querySelectorAll('.page').forEach(p=>p.classList.remove('active'));
  $(page+'Page').classList.add('active');
  document.querySelectorAll('.nav-item').forEach(b=>b.classList.toggle('active',b.dataset.page===page));
  const titles={dashboard:'Dashboard',transactions:'Transaksi',categories:'Kategori',reports:'Laporan'};
  $('pageTitle').textContent=titles[page];$('sidebar').classList.remove('open');
  if(page==='transactions')loadTransactions(); if(page==='categories')loadCategories(); if(page==='reports')loadReport();
}
document.querySelectorAll('.nav-item').forEach(b=>b.addEventListener('click',()=>switchPage(b.dataset.page)));
document.querySelectorAll('[data-goto]').forEach(b=>b.addEventListener('click',()=>switchPage(b.dataset.goto)));
$('menuBtn').onclick=()=>$('sidebar').classList.toggle('open');
$('quickAdd').onclick=$('addTransaction').onclick=()=>openTransaction();
$('addCategory').onclick=()=>{$('categoryForm').reset();showModal('categoryModal');};

async function loadCategories(){
  categories=await api('/api/categories');
  const grid=$('categoryGrid');
  grid.innerHTML=categories.map(c=>`<article class="category-card"><div class="category-color" style="background:${escapeHTML(c.color)}22;border:2px solid ${escapeHTML(c.color)}"></div><div><b>${escapeHTML(c.name)}</b><small>${c.type==='income'?'Pemasukan':'Pengeluaran'}</small></div><div class="row-actions"><button class="icon-btn delete" title="Hapus kategori" onclick="removeCategory(${c.id})">⌫</button></div></article>`).join('')||'<div class="empty">Belum ada kategori.</div>';
  updateCategoryOptions();
}
function updateCategoryOptions(){
  const type=$('transactionType').value;
  const list=categories.filter(c=>c.type===type);
  $('categoryInput').innerHTML=list.map(c=>`<option value="${c.id}">${escapeHTML(c.name)}</option>`).join('');
}
$('transactionType').addEventListener('change',updateCategoryOptions);
function escapeHTML(s){return String(s??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}
function openTransaction(t=null){
  $('transactionForm').reset();$('transactionId').value=t?.id||'';
  $('transactionModalTitle').textContent=t?'Edit transaksi':'Tambah transaksi';
  $('transactionType').value=t?.type||'expense';updateCategoryOptions();
  $('titleInput').value=t?.title||'';$('amountInput').value=t?.amount||'';
  $('categoryInput').value=t?.category_id||categories.find(c=>c.type===$('transactionType').value)?.id||'';
  $('dateInput').value=t?.date||dateISO(today);$('noteInput').value=t?.note||'';
  showModal('transactionModal');
}
async function loadTransactions(){
  const p=new URLSearchParams();
  if($('searchInput').value)p.set('q',$('searchInput').value);
  if($('typeFilter').value)p.set('type',$('typeFilter').value);
  if($('fromFilter').value)p.set('from',$('fromFilter').value);
  if($('toFilter').value)p.set('to',$('toFilter').value);
  transactions=await api('/api/transactions?'+p.toString());
  renderTransactions();
}
function transactionRow(t,actions=true){
  const income=t.type==='income';
  return `<tr><td><div class="transaction-name"><span class="transaction-symbol ${income?'':'expense'}">${income?'↗':'↘'}</span>${escapeHTML(t.title)}</div></td><td>${escapeHTML(t.category)}</td><td>${dateText(t.date)}</td>${actions?`<td><span class="type-badge ${t.type}">${income?'Pemasukan':'Pengeluaran'}</span></td>`:''}<td class="right ${income?'amount-income':'amount-expense'}">${income?'+':'−'} ${money(t.amount)}</td>${actions?`<td><div class="row-actions"><button class="icon-btn" title="Edit" onclick="editTransaction(${t.id})">✎</button><button class="icon-btn delete" title="Hapus" onclick="removeTransaction(${t.id})">⌫</button></div></td>`:''}</tr>`;
}
function renderTransactions(){
  $('transactionRows').innerHTML=transactions.map(t=>transactionRow(t)).join('')||'<tr><td colspan="6" class="empty">Tidak ada transaksi yang cocok.</td></tr>';
  $('transactionCount').textContent=`Menampilkan ${transactions.length} transaksi`;
}
async function refreshDashboard(){
  const s=await api(`/api/summary?from=${monthStart}&to=${monthEnd}`);
  $('balanceValue').textContent=money(s.balance);$('incomeValue').textContent=money(s.income);$('expenseValue').textContent=money(s.expense);$('countValue').textContent=s.count;
  $('donutTotal').textContent=money(s.income+s.expense);$('legendIncome').textContent=money(s.income);$('legendExpense').textContent=money(s.expense);
  const recent=await api('/api/transactions');
  $('recentRows').innerHTML=recent.slice(0,5).map(t=>transactionRow(t,false)).join('')||'<tr><td colspan="4" class="empty">Belum ada transaksi. Tambahkan transaksi pertamamu.</td></tr>';
  const monthly=await api('/api/report/monthly?year='+today.getFullYear());
  const months=['Jan','Feb','Mar','Apr','Mei','Jun','Jul','Agu','Sep','Okt','Nov','Des'];
  const income=Array(12).fill(0),expense=Array(12).fill(0);
  monthly.forEach(x=>{const i=Number(x.month)-1;income[i]=x.income;expense[i]=x.expense;});
  if(cashChart)cashChart.destroy();
  cashChart=new Chart($('cashChart'),{type:'bar',data:{labels:months,datasets:[{label:'Pemasukan',data:income,backgroundColor:'#4b76e8',borderRadius:5},{label:'Pengeluaran',data:expense,backgroundColor:'#f3a15d',borderRadius:5}]},options:{responsive:true,maintainAspectRatio:false,plugins:{legend:{position:'bottom',labels:{usePointStyle:true,boxWidth:7,font:{family:'DM Sans',size:10}}}},scales:{x:{grid:{display:false},ticks:{font:{size:10}}},y:{grid:{color:'#f0f2f6'},ticks:{font:{size:9},callback:v=>v>=1000000?(v/1000000)+'jt':v>=1000?(v/1000)+'rb':v}}}}});
  if(donutChart)donutChart.destroy();
  donutChart=new Chart($('donutChart'),{type:'doughnut',data:{labels:['Pemasukan','Pengeluaran'],datasets:[{data:[s.income,s.expense],backgroundColor:['#16a37a','#f39a4b'],borderWidth:0,hoverOffset:4}]},options:{responsive:true,maintainAspectRatio:false,cutout:'76%',plugins:{legend:{display:false}}}});
}
async function editTransaction(id){const t=transactions.find(x=>x.id===id);if(t)openTransaction(t);}
async function removeTransaction(id){if(!confirm('Hapus transaksi ini? Tindakan ini tidak dapat dibatalkan.'))return;try{await api('/api/transactions/'+id,{method:'DELETE'});toast('Transaksi berhasil dihapus');await loadTransactions();await refreshDashboard();}catch(e){toast(e.message);}}
async function removeCategory(id){if(!confirm('Hapus kategori ini?'))return;try{await api('/api/categories/'+id,{method:'DELETE'});toast('Kategori dihapus');await loadCategories();}catch(e){toast(e.message);}}
$('transactionForm').addEventListener('submit',async e=>{
  e.preventDefault();
  const id=$('transactionId').value;
  const payload={title:$('titleInput').value.trim(),type:$('transactionType').value,amount:Number($('amountInput').value),category_id:Number($('categoryInput').value),date:$('dateInput').value,note:$('noteInput').value.trim()};
  try{await api(id?'/api/transactions/'+id:'/api/transactions',{method:id?'PUT':'POST',body:JSON.stringify(payload)});closeModal('transactionModal');toast(id?'Transaksi diperbarui':'Transaksi berhasil ditambahkan');await loadCategories();await refreshDashboard();if($('transactionsPage').classList.contains('active'))await loadTransactions();}catch(err){toast(err.message);}
});
$('categoryForm').addEventListener('submit',async e=>{
  e.preventDefault();try{await api('/api/categories',{method:'POST',body:JSON.stringify({name:$('categoryName').value.trim(),type:$('categoryType').value,color:$('categoryColor').value})});closeModal('categoryModal');toast('Kategori berhasil ditambahkan');await loadCategories();}catch(err){toast(err.message);}
});
let searchTimer;
$('searchInput').addEventListener('input',()=>{clearTimeout(searchTimer);searchTimer=setTimeout(loadTransactions,250);});
['typeFilter','fromFilter','toFilter'].forEach(id=>$(id).addEventListener('change',loadTransactions));
$('resetFilter').onclick=()=>{$('searchInput').value='';$('typeFilter').value='';$('fromFilter').value='';$('toFilter').value='';loadTransactions();};
async function loadReport(){
  const year=$('reportYear').value||String(today.getFullYear());
  const data=await api('/api/report/monthly?year='+year);
  const income=data.reduce((a,x)=>a+x.income,0),expense=data.reduce((a,x)=>a+x.expense,0);
  $('reportIncome').textContent=money(income);$('reportExpense').textContent=money(expense);$('reportBalance').textContent=money(income-expense);
  const months=['Jan','Feb','Mar','Apr','Mei','Jun','Jul','Agu','Sep','Okt','Nov','Des'],a=Array(12).fill(0),b=Array(12).fill(0);
  data.forEach(x=>{a[Number(x.month)-1]=x.income;b[Number(x.month)-1]=x.expense;});
  if(reportChart)reportChart.destroy();
  reportChart=new Chart($('reportChart'),{type:'line',data:{labels:months,datasets:[{label:'Pemasukan',data:a,borderColor:'#4169e1',backgroundColor:'#4169e11c',fill:true,tension:.35},{label:'Pengeluaran',data:b,borderColor:'#f39a4b',backgroundColor:'#f39a4b1c',fill:true,tension:.35}]},options:{responsive:true,maintainAspectRatio:false,plugins:{legend:{position:'bottom',labels:{usePointStyle:true,boxWidth:7}}},scales:{x:{grid:{display:false}},y:{grid:{color:'#f0f2f6'},ticks:{callback:v=>v>=1000000?(v/1000000)+'jt':v>=1000?(v/1000)+'rb':v}}}}});
}
$('reportYear').innerHTML=Array.from({length:6},(_,i)=>today.getFullYear()-i).map(y=>`<option value="${y}">${y}</option>`).join('');
$('reportYear').addEventListener('change',loadReport);
async function init(){try{await loadCategories();await refreshDashboard();}catch(e){toast('Gagal memuat data: '+e.message);}}
init();
