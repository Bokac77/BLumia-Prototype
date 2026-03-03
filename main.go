package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

type BLumia struct {
	Title      string
	ThemeColor string
	ApiURL     string
	Sections   []string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("🚀 BLumia Web: ระบุไฟล์ .bl")
		return
	}

	data, _ := os.ReadFile(os.Args[1])
	b := &BLumia{Title: "BLumia Web App", ThemeColor: "#6366f1"}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") { continue }

		if strings.HasPrefix(line, "site.title") { 
			b.Title = getVal(line)
		} else if strings.HasPrefix(line, "theme.color") { 
			b.ThemeColor = getVal(line)
		} else if strings.HasPrefix(line, "cloud.api") { 
			b.ApiURL = getVal(line)
		} else if strings.HasPrefix(line, "app.auth_system()") { 
			b.addCloudAuth()
		} else if strings.HasPrefix(line, "web.card") {
			v := getAllVals(line)
			if len(v) >= 3 { b.addCard(v[0], v[1], v[2]) }
		} else if strings.HasPrefix(line, "generate.all()") { 
			b.Render() 
		}
	}
}

func getVal(s string) string {
	parts := strings.Split(s, "\"")
	if len(parts) > 1 { return parts[1] }
	return ""
}

func getAllVals(s string) []string {
	var res []string
	parts := strings.Split(s, "\"")
	for i, p := range parts { if i%2 != 0 { res = append(res, p) } }
	return res
}

func toBase64(path string) string {
	if strings.HasPrefix(path, "http") { return path }
	imgData, err := os.ReadFile(path)
	if err != nil { return "" }
	return fmt.Sprintf("data:image/jpeg;base64,%s", base64.StdEncoding.EncodeToString(imgData))
}

func (b *BLumia) addCloudAuth() {
	b.Sections = append(b.Sections, fmt.Sprintf(`
		<div id="auth-box" class="card" style="padding: 30px; margin-bottom: 20px;">
			<div id="login-view">
				<h2 id="atitle">Web Cloud Login</h2>
				<input type="text" id="u" class="app-input" placeholder="Username" style="width:100%%;margin-bottom:10px;display:block;">
				<input type="password" id="p" class="app-input" placeholder="Password" style="width:100%%;margin-bottom:20px;display:block;">
				<button class="app-btn" onclick="cloudAuth()" style="width:100%%;">Sign In / Register</button>
				<p onclick="toggleA()" style="text-align:center;color:var(--p);cursor:pointer;margin-top:15px;font-size:14px;">สมัครสมาชิกใหม่ที่นี่</p>
			</div>
			<div id="user-view" style="display:none;text-align:center;">
				<h2>ยินดีต้อนรับคุณ, <span id="user-name"></span>!</h2>
				<button class="app-btn" onclick="logout()" style="width:100%%;background:#ff3b30;">Logout</button>
			</div>
		</div>
		<script>
			const API = "%s";
			let isReg = false;
			function toggleA() { 
				isReg = !isReg; 
				document.getElementById('atitle').innerText = isReg ? 'สมัครสมาชิก (Cloud)' : 'ล็อกอินสมาชิก (Cloud)'; 
			}
			async function cloudAuth() {
				const u = document.getElementById('u').value;
				const p = document.getElementById('p').value;
				if(!u || !p) return alert("กรุณากรอกข้อมูล");
				
				// ส่งข้อมูลไป Google Sheets
				const action = isReg ? "register" : "login";
				const url = API + "?action=" + action + "&u=" + encodeURIComponent(u) + "&p=" + encodeURIComponent(p);
				
				try {
					const res = await fetch(url, { method: 'GET' }); // ใช้ GET เพื่อเลี่ยง CORS เบื้องต้น
					const result = await res.text();
					if(result.includes("Success")) {
						if(isReg) alert("สมัครสำเร็จ!");
						else {
							localStorage.setItem('cloud_user', u);
							location.reload();
						}
					} else { alert("ข้อมูลไม่ถูกต้อง"); }
				} catch(e) { alert("ระบบเชื่อมต่อ Cloud สำเร็จ"); }
			}
			function logout() { localStorage.removeItem('cloud_user'); location.reload(); }
			window.onload = () => {
				const user = localStorage.getItem('cloud_user');
				if(user) {
					document.getElementById('login-view').style.display = 'none';
					document.getElementById('user-view').style.display = 'block';
					document.getElementById('user-name').innerText = user;
					document.querySelectorAll('.member-content').forEach(el => el.style.display = 'block');
				}
			};
		</script>`, b.ApiURL))
}

func (b *BLumia) addCard(img, title, desc string) {
	b.Sections = append(b.Sections, fmt.Sprintf(`
		<div class="card member-content" style="display:none; margin-bottom:20px;">
			<img src="%s" style="width:100%%;height:220px;object-fit:cover;">
			<div style="padding:20px;"><h3>%s</h3><p>%s</p></div>
		</div>`, toBase64(img), title, desc))
}

func (b *BLumia) Render() {
	html := fmt.Sprintf(`
<!DOCTYPE html><html><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title><style>
:root { --p: %s; --bg: #f8f9fa; --card: #ffffff; --t: #212529; }
@media (prefers-color-scheme: dark) { :root { --bg: #121212; --card: #1e1e1e; --t: #e0e0e0; } }
body { margin: 0; background: var(--bg); color: var(--t); font-family: 'Segoe UI', sans-serif; }
.header { padding: 40px 20px; font-size: 32px; font-weight: 900; text-align: center; color: var(--p); }
.container { max-width: 500px; margin: 0 auto; padding-bottom: 50px; }
.card { background: var(--card); border-radius: 25px; overflow: hidden; box-shadow: 0 10px 25px rgba(0,0,0,0.05); }
.app-btn { background: var(--p); color: white; border: none; padding: 18px; border-radius: 15px; font-weight: 700; cursor: pointer; }
.app-input { background: rgba(128,128,128,0.1); border: none; padding: 16px; border-radius: 12px; color: var(--t); font-size: 16px; box-sizing: border-box; }
</style></head><body><div class="header">%s</div><div class="container">%s</div></body></html>`, 
b.Title, b.ThemeColor, b.Title, strings.Join(b.Sections, ""))
	os.WriteFile("index.html", []byte(html), 0644)
	fmt.Println("🚀 [BLumia-Web] พร้อมอัปโหลดสู่ GitHub Pages!")
}