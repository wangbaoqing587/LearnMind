//go:build desktopcheck

// A separate, test-only executable starts the real Wails window with a
// private database. Its own web view verifies assets and same-origin requests.
package main

import (
	"context"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Smoke struct{ ctx context.Context }

func (s *Smoke) Finish(message string) {
	file, readErr := os.ReadFile(filepath.Join(os.Getenv("LEARNMIND_DATA"), "trend.csv"))
	if readErr != nil || !strings.HasPrefix(string(file), "\uFEFF开始日期(UTC)") || strings.Count(string(file), "\r\n") != 31 {
		log.Printf("desktopcheck CSV contents invalid, size=%d", len(file))
		if message == "OK" {
			message = "CSV not saved"
		}
	}
	log.Printf("desktopcheck %s", message)
	if message != "OK" {
		os.Exit(1)
	}
	runtime.Quit(s.ctx)
}
func init() {
	configureCheck = func(a *options.App) {
		dir, e := os.MkdirTemp("", "learnmind-check-")
		if e != nil {
			panic(e)
		}
		os.Setenv("LEARNMIND_DATA", dir)
		os.Setenv("LEARNMIND_LOCAL_MAIL", "1")
		fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/chat/completions" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"id":"pricing-test","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1000,"completion_tokens":500,"total_tokens":1500,"prompt_cache_hit_tokens":800,"prompt_cache_miss_tokens":200}}`))
		}))
		os.Setenv("SSRF_WHITELIST", "127.0.0.1")
		a.OnShutdown = func(context.Context) { fixture.Close() }
		s := new(Smoke)
		a.Bind = append(a.Bind, s)
		// Exercise the real binding and file writer in the isolated test directory.
		a.Bind[0].(*UsageExport).choose = func(_ context.Context, _ runtime.SaveDialogOptions) (string, error) {
			return filepath.Join(dir, "trend.csv"), nil
		}
		time.AfterFunc(32*time.Second, func() { log.Fatal("desktopcheck: timeout") })
		a.OnDomReady = func(ctx context.Context) {
			s.ctx = ctx
			runtime.WindowExecJS(ctx, `(async()=>{
 const fixtureURL=`+strconv.Quote(fixture.URL+"/v1")+`
 const wait=ms=>new Promise(resolve=>setTimeout(resolve,ms))
 try{
 for(let n=0;n<100&&!document.querySelector('.entry input');n++)await wait(100)
 if(!document.querySelector('.entry input'))throw Error("login view missing")
 const post=async(path,body,token="")=>{
 const result=await fetch("/api/v1/"+path,{method:"POST",headers:{"Content-Type":"application/json",Authorization:"Bearer "+token},body:JSON.stringify(body)})
 if(!result.ok)throw Error("HTTP "+result.status+" "+path)
 return result.json()}
 const Email="desktop-test@example.invalid"
 const code=await post("account",{Email,Action:"verify"})
 const user=await post("account",{Email,Action:"register",Code:code.LocalCode,Password:"desktop-demo-only"})
 const library=await post("libraries",{Name:"desktop check"},user.Token)
 const data=await post("workspace",{},user.Token)
 if(data.Libraries[0]?.ID!==library.ID)throw Error("workspace mismatch")
 for(const kind of ["chat","embedding","rerank"]){
 const reply=await fetch("/api/v1/models/providers?model_type="+kind,{headers:{Authorization:"Bearer "+user.Token}})
 if(!reply.ok)throw Error("catalog "+reply.status)
 const {data:providers}=await reply.json()
 const vendor=providers.find(p=>p.value==="aliyun")
 if(providers.length!==({chat:26,embedding:19,rerank:16})[kind]||providers[0]?.value!=="generic"||!vendor?.defaultUrls[kind]||!vendor.icon.startsWith("data:image/svg+xml")||
 !vendor.models?.length||vendor.models.some(m=>m.type!==kind))throw Error("catalog mismatch "+kind)
 }
 // Check the rendered controls in WebKit as well as the HTTP round trip.
 for(const [type,value] of [["email",Email],["password","desktop-demo-only"]]){
 const field=document.querySelector(".entry input[type="+type+"]")
 field.value=value
 field.dispatchEvent(new Event("input",{bubbles:true}))
 }
 document.querySelector(".entry button.primary").click()
 const libraryNav=()=>[...document.querySelectorAll(".rail button")].find(b=>b.textContent.trim()==="学习资料")
 for(let n=0;n<100&&!libraryNav();n++)await wait(50)
 if(!libraryNav())throw Error("library navigation missing")
 const rail=document.querySelector("aside.rail")
 const handle=rail.querySelector('[role="separator"]')
 const toggle=rail.querySelector(".rail-toggle")
 const press=key=>handle.dispatchEvent(new KeyboardEvent("keydown",{key,bubbles:true,cancelable:true}))
 const checkLayout=async width=>{
 for(let n=0;n<60;n++){
 const body=document.querySelector("main.body").getBoundingClientRect()
 if(rail.offsetWidth===width&&Math.abs(body.left-width)<1&&Math.abs(body.right-document.documentElement.clientWidth)<1)return
 await wait(25)
 }
 throw Error("sidebar failed to reach "+width)
 }
 press("End")
 await checkLayout(280)
 toggle.click()
 await checkLayout(48)
 if(rail.querySelector(".brand")||!rail.querySelector(".user-avatar"))throw Error("compact sidebar mismatch")
 libraryNav().click()
 await wait(100)
 if(libraryNav().getAttribute("aria-current")!=="page")throw Error("compact navigation failed")
 toggle.click()
 await checkLayout(280)
 press("ArrowLeft")
 await checkLayout(260)
 await wait(100)
 const card=document.querySelector(".library-tile")
 if(!card||!card.textContent.includes("desktop check")||document.querySelector(".library-filters"))throw Error("library overview mismatch")
 card.click()
 await wait(150)
 const filters=[...document.querySelectorAll(".library-filters [role=combobox]")]
 if(filters.length!==3||filters.some(b=>b.getBoundingClientRect().height!==40||
 !b.querySelector(".select-arrow")||getComputedStyle(b).backgroundImage!=="none"))throw Error("library controls mismatch")
 const format=filters[1]
 format.click()
 await wait(100)
 const menu=document.getElementById(format.getAttribute("aria-controls"))
 if(!menu||menu.getAttribute("role")!=="listbox"||menu.getBoundingClientRect().bottom>innerHeight||
 menu.getBoundingClientRect().top<0)throw Error("format popup mismatch")
 for(const key of ["ArrowDown","Enter"])format.dispatchEvent(new KeyboardEvent("keydown",{key,bubbles:true,cancelable:true}))
 await wait(100)
 if(format.textContent.trim()!=="PDF"||menu.isConnected)throw Error("format selection failed")
 filters[2].click()
 await wait(100)
 const ready=[...document.querySelectorAll("[role=option]")].find(o=>o.textContent.trim()==="已就绪")
 if(!ready)throw Error("status menu missing")
 ready.click()
 await wait(100)
 if(filters[2].textContent.trim()!=="已就绪"||!document.querySelector(".filter-summary"))throw Error("status selection failed")
 document.querySelector(".library-path button").click()
 await wait(100)
 if(!document.querySelector(".library-tile"))throw Error("library return failed")
 const userMenu=document.querySelector('[aria-label="用户菜单"]')
 userMenu.dispatchEvent(new MouseEvent("click",{detail:1,bubbles:true}))
 await wait(100)
 const firstItem=document.querySelector('#user-dropdown button')
 if(!firstItem||document.activeElement===firstItem)throw Error("unexpected pointer menu focus")
 const keyMenu=key=>document.dispatchEvent(new KeyboardEvent("keydown",{key,bubbles:true,cancelable:true}))
 keyMenu("Escape")
 await wait(60)
 if(document.activeElement!==userMenu)throw Error("menu trigger not restored")
 userMenu.click()
 await wait(100)
 const items=document.querySelectorAll('#user-dropdown button')
 if(document.activeElement!==items[0])throw Error("keyboard menu focus missing")
 keyMenu("ArrowDown")
 if(document.activeElement!==items[1])throw Error("menu navigation failed")
 keyMenu("ArrowUp")
 items[0].click()
 await wait(180)
 const profileForm=document.querySelector('.settings-modal-shell form')
 if(profileForm.innerText.includes("Token 预算"))throw Error("budget still in personal profile")
 if(!profileForm.querySelector('header + .identity + .account-details')||profileForm.innerText.includes('个人资料与学习偏好')||!profileForm.querySelector('button.primary + dl:last-child .edit-password'))throw Error("profile order mismatch")
 const fields=[...document.querySelectorAll('.account-details dd')].map(el=>el.innerText.trim())
 if(fields.length!==5||!data.UserID||fields[0]!==data.UserID||fields[1]!==Email||fields[2]!==Email||!fields[3].includes(String(new Date(data.RegisteredAt).getFullYear())))throw Error("profile information mismatch")
 document.querySelector('.edit-password').click()
 await wait(120)
 if(document.querySelector('.settings-modal-shell h1')?.innerText!=='密码修改'||document.querySelector('.settings-nav').innerText.includes('账号与安全'))throw Error("password navigation mismatch")
 if(document.querySelectorAll('.settings-modal-shell input[type=password]').length!==2)throw Error("password editor missing")
 document.querySelector('.settings-modal-shell .close-btn').click()
 await wait(120)
 userMenu.click()
 await wait(100)
 ;[...document.querySelectorAll('#user-dropdown button')].find(el=>el.textContent.trim()==="模型配置").click()
 const settingsBtn=label=>[...document.querySelectorAll('.settings-modal-shell button')].find(el=>el.textContent.trim()===label)
 for(let n=0;n<60&&(!settingsBtn("验证并启用")||settingsBtn("验证并启用").disabled);n++)await wait(50)
 const priceFields=()=>[...document.querySelectorAll('.price-fields input')]
 if(priceFields().length!==3)throw Error("missing token price controls")
 const edit=(el,v)=>{el.focus();el.value=v;el.dispatchEvent(new Event("input",{bubbles:true}));el.blur()}
 edit(document.querySelector('.settings-modal-shell input[type=url]'),fixtureURL)
 edit(document.querySelector('.settings-modal-shell input[placeholder="模型 ID"]'),"pricing-fixture")
 for(const [i,price] of ["4","0.5","8"].entries())edit(priceFields()[i],price)
 await wait(50)
 settingsBtn("验证并启用").click()
 for(let n=0;n<80&&document.querySelector(".settings-modal-shell .badge")?.textContent.trim()!=="已启用";n++)await wait(50)
 if(!settingsBtn("停用"))throw Error("price save failed "+document.querySelector(".connection-result")?.textContent)
 settingsBtn("向量模型").click()
 await wait(70)
 if(priceFields().length||document.querySelectorAll(".model-row input[type=number]").length!==1)throw Error("input-only pricing mismatch")
 settingsBtn("生成模型").click()
 await wait(100)
 if(priceFields().map(el=>el.value).join(",")!=="4,0.5,8")throw Error("prices not restored")
 settingsBtn("用量记录").click()
 for(let n=0;n<60&&!document.querySelector(".usage .trend");n++)await wait(50)
 if(document.querySelectorAll(".usage .metric").length!==3||document.querySelectorAll(".usage table").length!==2||!document.querySelector(".usage .plot svg"))throw Error("usage overview mismatch")
 if(document.querySelector(".metric strong").textContent.trim()!=="¥0.0052")throw Error("unexpected pricing total")
 for(const table of document.querySelectorAll(".usage table")){
    table.querySelector("summary").click()
    await wait(60)
    const parts=[...table.querySelectorAll(".breakdown div")].map(el=>el.textContent.split("¥")[1])
    if(parts.join(",")!=="0.0008,0.0004,0.004"||!table.querySelector("details").open)throw Error("cost split mismatch")
 }
 document.querySelector(".usage .trend .buttons button:last-child").click()
 for(let n=0;n<100&&!document.querySelector(".settings-modal-shell .toast")?.textContent.includes("已导出");n++)await wait(50)
 const toast=document.querySelector(".settings-modal-shell .toast")
 if(!toast||!toast.textContent.includes("已导出"))throw Error("usage export failed "+toast?.textContent+" binding "+typeof window.go.main.UsageExport?.SaveTrend)
 // Query, review, enable, update without probing, then read a second
 // provider's public table through the already enabled generation model.
 settingsBtn("模型配置").click()
 const until=async(predicate,description)=>{
   for(let i=0;i<120;i++){if(predicate())return;await wait(35)}
   throw Error(description+" "+(document.querySelector(".lookup .error,.connection-result")?.textContent||""))
 }
 const selectPriceModel=async (search,model)=>{
   await until(()=>document.querySelector(".provider-value:not(:disabled)"),"provider selector")
   document.querySelector(".provider-value").click()
   await wait(50)
   edit(document.querySelector('input[aria-label="搜索服务商"]'),search)
   await wait(50)
   const first=document.querySelector(".provider-option")
   if(!first)throw Error("missing provider "+search)
   first.click()
   await wait(70)
   edit(document.querySelector('.settings-modal-shell input[placeholder="模型 ID"]'),model)
   await wait(50)
   const input=document.querySelector('.settings-modal-shell input[placeholder="模型 ID"]')
   input.dispatchEvent(new KeyboardEvent("keydown",{key:"Escape",bubbles:true,cancelable:true}))
   await wait(50)
 }
 await selectPriceModel("深度求索","deepseek-flash")
 edit(document.querySelector(".settings-modal-shell input[type=password]"),"fixture-price")
 settingsBtn("查询价格").click()
 await until(()=>settingsBtn("填入单价"),"no quote")
 if(!document.querySelector(".quote").textContent.includes("高峰")||priceFields()[0].value)throw Error("price preview changed draft")
 settingsBtn("填入单价").click()
 await wait(80)
 if(priceFields().map(el=>el.value).join(",")!=="1,0.02,4")throw Error("misapplied quote")
 settingsBtn("验证并启用").click()
 await until(()=>settingsBtn("停用"),"enable quoted model")
 settingsBtn("查询价格").click()
 await until(()=>settingsBtn("保存并采用"),"saved price action")
 settingsBtn("保存并采用").click()
 await until(()=>!document.querySelector(".quote")&&settingsBtn("停用"),"save quote")
 const savedQuote=await post("workspace",{},user.Token)
 if(savedQuote.ModelPrices.length!==1||savedQuote.Usage.length!==2||![0.002216,0.004432].some(n=>Math.abs(n-savedQuote.Usage.find(r=>r.Model==='deepseek-flash')?.Cost)<1e-10))throw Error("saved quote or metering mismatch")
 await selectPriceModel("zhipu","glm-5.3")
 settingsBtn("AI 查价").click()
 await until(()=>document.querySelector("dialog form button[value=ok]"),"AI billing confirmation")
 document.querySelector("dialog form button[value=ok]").click()
 await until(()=>settingsBtn("填入单价"),"AI quote missing")
 if(!document.querySelector(".quote details")?.textContent.includes("GLM-5.3"))throw Error("source row missing")
 settingsBtn("填入单价").click()
 await wait(80)
 if(priceFields().map(el=>el.value).join(",")!=="8,2,28")throw Error("AI price mismatch")
 edit(document.querySelector(".settings-modal-shell input[type=password]"),"fixture-price")
 settingsBtn("验证并启用").click()
 await until(()=>settingsBtn("停用"),"enable AI price")
 settingsBtn("向量模型").click()
 await wait(90)
 settingsBtn("生成模型").click()
 await wait(100)
 if(priceFields().map(el=>el.value).join(",")!=="8,2,28"||!document.querySelector(".lookup .meta"))throw Error("price not restored")
 const finalData=await post("workspace",{},user.Token)
 if(finalData.ModelPrices.length!==2||!finalData.Usage.some(r=>r.Purpose==="AI 查价")||!finalData.Usage.some(r=>r.Model==='glm-5.3'&&Math.abs(r.Cost-.0172)<1e-10))throw Error("AI pricing metering mismatch")
 settingsBtn("重排序").click()
 await wait(120)
 await selectPriceModel("阿里云","qwen3-rerank")
 settingsBtn("查询价格").click()
 await until(()=>settingsBtn("填入单价"),"official rerank amount")
 const detail="https://help.aliyun.com/zh/model-studio/qwen3-rerank"
 if(!document.querySelector(".quote details")?.textContent.includes("北京")||document.querySelector(".quote a").href!==detail||document.querySelector(".quote").textContent.includes("0.749"))throw Error("wrong source or region")
 settingsBtn("指定官网页面").click()
 await wait(70)
 const pageInput=document.querySelector('[aria-label="官方定价页面链接"]')
 if(document.activeElement!==pageInput)throw Error("price page focus")
 edit(pageInput,detail)
 await until(()=>!settingsBtn("从此页查价").disabled,"price page URL input")
 settingsBtn("从此页查价").click()
 await until(()=>document.querySelector("dialog form button[value=ok]"),"rerank confirmation missing")
 document.querySelector("dialog form button[value=ok]").click()
 await until(()=>settingsBtn("填入单价"),"AI detail lookup failed")
 settingsBtn("填入单价").click()
 await wait(50)
 if(document.querySelector(".model-row input[type=number]").value!=="0.5")throw Error("rerank rate")
 edit(document.querySelector(".settings-modal-shell input[type=password]"),"fixture-price")
 settingsBtn("验证并启用").click()
 await until(()=>settingsBtn("停用"),"rerank enable")
 const ranking=await post("workspace",{},user.Token)
 if(!ranking.Usage.some(r=>r.Model==="qwen3-rerank"&&r.InputTokens===2000&&r.Cost===0.001))throw Error("rerank billing")
 if(!ranking.ModelPrices.some(p=>p.Name==="qwen3-rerank"&&p.Quote.SourceURL===detail&&p.Quote.CNY.input===.5))throw Error("rerank source mismatch")
 settingsBtn("用量记录").click()
 const budget=()=>document.querySelector(".usage #token-budget")
 await until(()=>budget(),"budget field")
 if(budget().value!=="0"||!document.querySelector("#budget-hint")?.innerText.includes("填 0")||!settingsBtn("保存预算").disabled)throw Error("budget defaults")
 for(const limit of [12345,0]){
   edit(budget(),String(limit))
   await until(()=>!settingsBtn("保存预算").disabled,"budget edit")
   settingsBtn("保存预算").click()
   await until(()=>settingsBtn("保存预算").disabled&&!document.querySelector(".settings-modal-shell .pending"),"budget save")
   const current=await post("workspace",{},user.Token)
   if(current.Profile.TokenBudget!==limit||current.Profile.Nickname!==ranking.Profile.Nickname)throw Error("budget write mismatch")
   settingsBtn("个人信息").click()
   await until(()=>settingsBtn("保存个人信息"),"return to profile")
   settingsBtn("用量记录").click()
   await until(()=>budget()?.value===String(limit),"budget not restored")
 }
 window.go.main.Smoke.Finish("OK")
 }catch(e){window.go.main.Smoke.Finish(String(e))}
 })()`)
		}
	}
}
