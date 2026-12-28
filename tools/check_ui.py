"""Exercise the developer UI fixture with Playwright. Pass its local URL and, optionally, a Chromium path."""
import sys
from math import sin, cos, tau
from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=sys.argv[2] if len(sys.argv)>2 else None)
    page = browser.new_page(viewport={'width':1180,'height':850})
    errors = []
    page.on('pageerror',lambda e:errors.append(str(e)))
    page.goto(sys.argv[1])
    page.wait_for_selector('.row',timeout=8000)
    page.set_default_timeout(3000)
    assert page.locator('.row').count()==6
    assert page.inner_text('#mode')=='Test only'
    assert 'Left Alt' in page.inner_text('#summary')
    box=page.locator('#pad').bounding_box()

    def draw(points, outcome):
        for i,(x,y) in enumerate(points):
            page.mouse.move(box['x']+x*box['width'],box['y']+y*box['height'])
            if i==0:
                page.mouse.down()
        page.mouse.up()
        actual = page.inner_text('#action')
        assert actual==outcome,(actual,outcome)

    draw([(.94,.8),(.94,.42)],'Volume up')
    draw([(.5,.07)],'Play / pause')
    draw([(.5+.17*cos(tau*i/28),.5+.24*sin(tau*i/28)) for i in range(29)],'Task view')
    draw([(.6,.5),(.25,.5)],'Snap left')
    page.click('[data-tab="1"]')
    page.click('[data-zone="west"]')
    page.fill('#keybind','g')
    page.click('#apply')
    draw([(.6,.5),(.25,.5)],'Ctrl+G')
    page.click('[data-profile="2"]')
    draw([(.6,.5),(.25,.5)],'Go back')
    page.click('[data-profile="0"]')
    draw([(.6,.5),(.25,.5)],'Ctrl+G')
    page.click('#reset')
    page.click('#yes')
    draw([(.6,.5),(.25,.5)],'Snap left')
    page.click('[data-tab="0"]')
    page.click('[data-zone="right"]')
    page.click('[data-action="zoom"]')
    draw([(.95,.6),(.95,.3)],'Zoom in')
    page.click('#power')
    assert page.inner_text('#power')=='Paused'
    page.click('#power')
    page.click('#summary button')
    assert page.input_value('#Key')=='0'
    page.click('#TestOnly')
    assert page.text_content('#mode')=='Live'
    assert page.is_checked('#LockCursor')
    page.click('#LockCursor')
    page.select_option('#Key','9')
    page.select_option('#Screen','true')
    page.click('#Auto')
    page.click('#Reverse')
    page.click('[data-page="studio"]')
    assert all(s in page.inner_text('#summary') for s in ['F9','Screen edges','Automatic'])
    draw([(.95,.6),(.95,.3)],'Zoom out')
    page.click('[data-page="tuning"]')
    assert not page.is_checked('#LockCursor')
    page.click('#LockCursor')
    page.select_option('#Key','0')
    page.click('[data-page="studio"]')
    assert 'Left Alt' in page.inner_text('#summary')
    for paused,label in [(True,'Paused'), (False,'Active')]:
        page.evaluate('(p)=>window.feedback({Paused:p, Warning:""})',paused)
        assert page.inner_text('#power')==label
    assert page.is_checked('#LockCursor')
    for width in [375,610,760,900,1024,1440]:
        page.set_viewport_size({'width':width,'height':800})
        for name in ['guide','tuning','studio']:
            page.click('[data-page="'+name+'"]')
            assert page.evaluate('document.body.scrollWidth<=innerWidth'),(name,width)
    assert not errors,errors
    browser.close()
    print('Gesture, profile, shortcut, settings and layout checks passed.')
