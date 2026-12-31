"""Create a small, original bilingual EPUB with two chapters, navigation, CSS and a cover."""
import base64
import sys
from zipfile import ZipFile, ZIP_DEFLATED

def make(path, version):
    v3 = version == 3
    with ZipFile(path, "w") as book:
        book.writestr("mimetype", "application/epub+zip")
        def add(name, content):
            book.writestr(name, content, ZIP_DEFLATED)
        add("META-INF/container.xml", """<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
        <rootfiles><rootfile full-path="OEBPS/book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>""")
        def page(title, body):
            return f"""<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" xml:lang="zh">
            <head><title>{title}</title><link rel="stylesheet" type="text/css" href="style.css"/></head>
            <body>{body}</body></html>"""
        nav = '<item id="nav" href="nav.xhtml" properties="nav" media-type="application/xhtml+xml"/>' if v3 else ''
        modified = '<meta property="dcterms:modified">2025-01-01T00:00:00Z</meta>' if v3 else ''
        cover = 'properties="cover-image"' if v3 else ''
        add("OEBPS/book.opf", f"""<package xmlns="http://www.idpf.org/2007/opf" version="{version}.0" unique-identifier="uid">
        <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>岛上来信</dc:title><dc:creator>折页</dc:creator>
        <dc:identifier id="uid">urn:uuid:8ffec0c3-68b8-42b6-a02e-0a432133c466</dc:identifier><dc:language>zh-CN</dc:language>
        <meta name="cover" content="cover"/>{modified}</metadata>
        <manifest>{nav}<item id="toc" href="toc.ncx" media-type="application/x-dtbncx+xml"/>
        <item id="cover" href="cover.png" media-type="image/png" {cover}/>
        <item id="style" href="style.css" media-type="text/css"/>
        <item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/>
        </manifest><spine toc="toc"><itemref idref="a"/><itemref idref="b"/></spine></package>""")
        add("OEBPS/toc.ncx", """<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1">
        <head><meta name="dtb:uid" content="urn:uuid:8ffec0c3-68b8-42b6-a02e-0a432133c466"/></head>
        <docTitle><text>岛上来信</text></docTitle><navMap>
        <navPoint id="n1" playOrder="1"><navLabel><text>清晨</text></navLabel><content src="a.xhtml"/></navPoint>
        <navPoint id="n2" playOrder="2"><navLabel><text>夜航</text></navLabel><content src="b.xhtml"/></navPoint></navMap></ncx>""")
        if v3:
            add("OEBPS/nav.xhtml", page("目录", '<nav epub:type="toc"><ol><li><a href="a.xhtml">清晨</a></li><li><a href="b.xhtml">夜航</a></li></ol></nav>'))
        css = "h1 { color: #245678; } p { text-indent: 2em; }"
        if not v3:
            css += "p + p { margin-top: 1.5em; }"  # KF8 presentation warning W004
        add("OEBPS/style.css", css)
        add("OEBPS/cover.png", base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="))
        add("OEBPS/a.xhtml", page("清晨", '<h1>清晨</h1><p>海风吹过邮局的窗台。</p><img src="cover.png" alt="岛" style="max-width: 80%"/><a href="b.xhtml">下一章</a>'))
        long_text = "「風從海上來，船兒慢慢靠岸。」——這是第幾封信？" * 220
        add("OEBPS/b.xhtml", page("夜航", f'<h1>夜航</h1><p>灯塔亮了。A letter from the island.</p><p>{long_text}</p><p>終章：晚安，世界！</p>'))

if __name__ == "__main__":
    make(sys.argv[1], int(sys.argv[2]))
