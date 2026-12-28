"""Build the browser test fixture with Go WebAssembly. Never shipped in releases."""
import subprocess
import os
from base64 import b64encode
from pathlib import Path
from tempfile import TemporaryDirectory
import sys

root = Path(__file__).resolve().parents[1]
assets = root / 'ui'
html = (assets / 'index.html').read_text(encoding='utf8')
goroot = Path(subprocess.check_output(['go', 'env', 'GOROOT'], text=True).strip())
runtime = (goroot / 'lib/wasm/wasm_exec.js').read_text(encoding='utf8')
with TemporaryDirectory() as tmp:
    wasm = Path(tmp) / 'studio.wasm'
    subprocess.run(['go', 'build', '-trimpath', '-ldflags=-s -w', '-o', str(wasm), '.'],
                   env=dict(os.environ, GOOS='js', GOARCH='wasm'), check=True, cwd=root)
    code = b64encode(wasm.read_bytes()).decode()
boot = runtime + """
const go = new Go()
const bytes = Uint8Array.from(atob('%s'), c => c.charCodeAt(0))
WebAssembly.instantiate(bytes,go.importObject).then(({instance})=>{
  go.run(instance)
  launch()
})
""" % code
app = (assets / 'app.js').read_text(encoding='utf8').replace('/*BOOT*/\nlaunch()',boot)
html = html.replace('/*APP*/',app).replace('/*STYLE*/',(assets / 'style.css').read_text(encoding='utf8'))
html = html.replace('<!--ICONS-->',(assets / 'icons.svg').read_text(encoding='utf8'))
html = html.replace('</body>', '<template id="notices">'+(root/'NOTICE.txt').read_text(encoding='utf8').replace('<','&lt;')+'</template></body>')
Path(sys.argv[1]).write_text(html, encoding='utf8')
