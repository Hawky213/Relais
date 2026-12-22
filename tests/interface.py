"""Test local de la fenêtre, sans compte GitHub. Dépend de Playwright et Chromium."""
from pathlib import Path
import subprocess
import os
import tempfile

from playwright.sync_api import sync_playwright, expect

with tempfile.TemporaryDirectory() as tmp, sync_playwright() as engine:
    root = Path(tmp)
    binary = str(root / "relais")
    subprocess.run(["go", "build", "-o", binary, "."], check=True)
    env = {**os.environ, "XDG_CONFIG_HOME": tmp, "RELAIS_HEADLESS": "1"}
    server = subprocess.Popen([binary], env=env, stdout=subprocess.PIPE, text=True)
    try:
        url = server.stdout.readline().strip()
        browser = engine.chromium.launch(executable_path=os.getenv("CHROMIUM", "/usr/bin/chromium"))
        page = browser.new_page(viewport={"width": 1366, "height": 850})
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.set_default_timeout(12000)
        page.goto(url)
        assert page.request.post(url.split("#")[0]+"api",data={"Action":"list"}).status==403

        def click(text):
            page.get_by_text(text, exact=True).first.click()

        def done():
            expect(page.locator("dialog")).to_have_count(0,timeout=12000)

        def capture(name):
            if os.getenv("RELAIS_CAPTURES"):
                page.wait_for_timeout(3300)
                page.screenshot(path=os.path.join(os.environ["RELAIS_CAPTURES"], name+".png"))

        click("Paramètres")
        page.locator("dialog input").fill("PC Bureau")
        click("Enregistrer")
        done()
        click("Essayer les exemples")
        click("Créer les exemples")
        done()
        projects=page.locator(".project")
        expect(projects).to_have_count(4)
        capture("Relais")
        page.get_by_label("Grille").click()
        capture("Grille")
        page.get_by_label("Liste").click()
        page.get_by_label("Rechercher").fill("atlas")
        expect(projects).to_have_count(1)
        page.get_by_label("Effacer").click()
        projects.first.get_by_text("Push").click()
        page.locator("dialog input").fill("Test du menu")
        click("Enregistrer et envoyer")
        done()
        expect(projects.first).to_contain_text("À jour")
        projects.nth(2).get_by_text("Pull").click()
        click("Récupérer maintenant")
        done()
        expect(projects.nth(2)).to_contain_text("Réglage du contraste")
        click("Historique")
        page.locator(".entry").filter(has_text="Nouvelle page").get_by_text("Restaurer").click()
        click("Restaurer sur ce PC")
        done()
        expect(page.locator(".entry").first).to_contain_text("Restauration")
        click("Ajouter un projet")
        project=root/"Mon projet"
        project.mkdir()
        (project/"fichier.txt").write_text("salut")
        page.locator("dialog input").first.fill(str(project))
        click("Ajouter le projet")
        done()
        click("Mon projet")
        click("Enregistrer en local")
        page.locator("dialog input").fill("Premier commit")
        click("Enregistrer sur ce PC")
        done()
        expect(projects.last).to_contain_text("Premier commit")
        page.set_viewport_size({"width":390,"height":844})
        assert page.evaluate("document.documentElement.scrollWidth<=window.innerWidth")
        assert not errors, errors
        print("Interface, exemples, filtre, push, pull, restauration et import local validés.")
        browser.close()
    finally:
        server.terminate()
        server.wait()
