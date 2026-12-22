"""Gera os SVGs do README do perfil: cabeçalho, ficha do jogador, inventário e o Data Tetris.

Uso: python scripts/build.py --calendar cal.json --src src --out assets
"""
import argparse
import base64
import json
import pathlib
import random
import re

# Monocromático, como monitor de fósforo verde: hi = traço aceso, mid = meia intensidade, dim = grade apagada.
PALETTE = {'bg': '#000000', 'panel': '#030d06', 'hi': '#7dffa0', 'mid': '#2fd25c', 'dim': '#0f3d1d'}
W = 1200


def b64(path):
    return base64.b64encode(path.read_bytes()).decode()


def font_css(src):
    return ''.join(
        f"@font-face{{font-family:'{n}';src:url(data:font/woff2;base64,{b64(src / f)}) format('woff2');}}"
        for n, f in (('PS2P', 'PressStart2P.woff2'), ('VT', 'VT323.woff2')))


CSS = """
.t{font-family:'PS2P',monospace}.v{font-family:'VT',monospace}
.blink{animation:bl 1.1s steps(1) infinite}@keyframes bl{50%{opacity:0}}
.st{animation:tw 3s steps(2) infinite}@keyframes tw{50%{opacity:.12}}
"""

DEFS = """<filter id="glow" x="-20%" y="-50%" width="140%" height="200%"><feGaussianBlur stdDeviation="2.2" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>
<pattern id="scan" width="4" height="4" patternUnits="userSpaceOnUse"><rect width="4" height="2" fill="#000" opacity=".35"/></pattern>"""


def svg(T, h, body, css=''):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{h}" viewBox="0 0 {W} {h}">'
            f'<style>{T["fonts"]}{CSS}{css}</style><defs>{DEFS}'
            f'<radialGradient id="crt" cx=".5" cy=".45" r=".8"><stop offset="0" stop-color="{T["panel"]}"/><stop offset="1" stop-color="{T["bg"]}"/></radialGradient></defs>'
            f'<rect width="{W}" height="{h}" fill="url(#crt)"/>{frame(T, h)}{body}'
            f'<rect width="{W}" height="{h}" fill="url(#scan)"/></svg>')


def frame(T, h):
    return (f'<rect x="8" y="8" width="{W-16}" height="{h-16}" fill="none" stroke="{T["hi"]}" stroke-width="3" filter="url(#glow)"/>'
            f'<rect x="18" y="18" width="{W-36}" height="{h-36}" fill="none" stroke="{T["mid"]}" stroke-width="1.5" opacity=".6"/>')


def title(T, text, right=''):
    r = f'<text class="t" x="{W-52}" y="62" font-size="11" fill="{T["mid"]}" text-anchor="end">{right}</text>' if right else ''
    return f'<text class="t" x="52" y="62" font-size="15" fill="{T["hi"]}" filter="url(#glow)">{text}</text>{r}'


INVADER = ["00100000100", "00010001000", "00111111100", "01101110110", "11111111111", "10111111101", "10100000101", "00011011000"]


def sprite(ox, oy, color, px=6):
    r = ''.join(f'<rect x="{ox + x*px}" y="{oy + y*px}" width="{px}" height="{px}"/>' for y, row in enumerate(INVADER) for x, ch in enumerate(row) if ch == '1')
    return f'<g fill="{color}" class="bob">{r}</g>'


def header(T, score, rng):
    H = 400
    lanes = (250, 290, 330)
    pk = []
    for i, y in enumerate(lanes):
        dur = 6 + i * 1.5
        for k in range(6):
            col = T['hi'] if (i + k) % 2 else T['mid']
            pk.append(f'<rect class="pk" x="-40" y="{y-7}" width="14" height="14" fill="{col}" style="animation-duration:{dur}s;animation-delay:-{k*dur/6:.2f}s"/>')
    css = (f'.pk{{animation-name:fl;animation-timing-function:linear;animation-iteration-count:infinite}}@keyframes fl{{to{{transform:translateX({W+80}px)}}}}'
           '.bob{animation:bob 1.2s steps(2) infinite}@keyframes bob{50%{transform:translateY(6px)}}'
           '.cur{animation:bl 1s steps(1) infinite}')
    stars = ''.join(
        f'<rect class="st" x="{rng.randint(30, W-30)}" y="{rng.randint(30, 210)}" width="3" height="3" fill="{T["mid"]}" style="animation-delay:-{rng.uniform(0.2, 3):.2f}s"/>'
        for _ in range(40))
    lanes_svg = ''.join(f'<line x1="24" x2="{W-24}" y1="{y}" y2="{y}" stroke="{T["dim"]}" stroke-width="2" stroke-dasharray="6 6"/>' for y in lanes)
    body = f"""{stars}
<text class="t" x="52" y="62" font-size="13" fill="{T['mid']}">PLAYER 1</text><text class="t" x="{W-52}" y="62" font-size="13" fill="{T['mid']}" text-anchor="end">CREDIT 01</text>
<text class="t" x="{W/2}" y="62" font-size="13" fill="{T['hi']}" text-anchor="middle">HI {score:06d}</text>
<text class="t" x="{W/2}" y="138" font-size="46" fill="{T['hi']}" text-anchor="middle" filter="url(#glow)">CARLOS MADRID</text>
<text class="v" x="{W/2}" y="186" font-size="34" fill="{T['mid']}" text-anchor="middle">FULL STACK ENGINEER  ▸  DATA PIPELINES  ▸  GO · JAVA · REACT</text>
{sprite(80, 112, T['mid'])}{sprite(W-146, 112, T['mid'])}{lanes_svg}<g filter="url(#glow)">{''.join(pk)}</g>
<text class="t blink" x="{W/2}" y="{H-40}" font-size="14" fill="{T['hi']}" text-anchor="middle">INSERT COIN TO CONTINUE</text>"""
    return svg(T, H, body, css)


def player(T, src):
    H = 340
    rows = (
        ('CLASS', 'FULL STACK ENGINEER'),
        ('GUILD', 'SELLERS'),
        ('BASE', 'FLORIANÓPOLIS · SC'),
        ('MAIN', 'GO · JAVA / SPRING BOOT'),
        ('FRONT', 'REACT · TYPESCRIPT'),
        ('SPECIAL', 'DATA PIPELINES · BIGQUERY'),
    )
    lines = ''.join(
        f'<text class="t" x="400" y="{104 + i*30}" font-size="13" fill="{T["mid"]}">{k}</text>'
        f'<text class="v" x="560" y="{105 + i*30}" font-size="28" fill="{T["hi"]}">{v}</text>'
        for i, (k, v) in enumerate(rows))
    q = 104 + len(rows) * 30
    bar = ''.join(f'<rect x="{i*22}" y="0" width="18" height="18" fill="{T["hi"] if i < 3 else "none"}" stroke="{T["hi"]}" stroke-width="2"/>' for i in range(8))
    body = f"""{title(T, 'PLAYER SELECT')}
<rect x="52" y="86" width="216" height="216" fill="{T['bg']}" stroke="{T['hi']}" stroke-width="3"/>
<image x="60" y="94" width="200" height="200" style="image-rendering:pixelated" href="data:image/png;base64,{b64(src / 'face-green.png')}"/>
<text class="t blink" x="160" y="322" font-size="10" fill="{T['hi']}" text-anchor="middle">▶ P1 READY</text>
<line x1="330" y1="90" x2="330" y2="300" stroke="{T['dim']}" stroke-width="2" stroke-dasharray="4 6"/>
{lines}
<text class="t" x="400" y="{q}" font-size="13" fill="{T['mid']}">SIDE QUEST</text>
<text class="v" x="560" y="{q+1}" font-size="28" fill="{T['hi']}">RUST</text>
<g transform="translate(640 {q-17})">{bar}</g>
<text class="t blink" x="830" y="{q}" font-size="10" fill="{T['hi']}">LOADING...</text>"""
    return svg(T, H, body)


ICONS = (('go', 'GO'), ('openjdk', 'JAVA'), ('springboot', 'SPRING'), ('python', 'PYTHON'), ('typescript', 'TS'),
         ('react', 'REACT'), ('redux', 'REDUX'), ('tailwindcss', 'TAILWIND'), ('vite', 'VITE'), ('mui', 'MUI'),
         ('googlebigquery', 'BIGQUERY'), ('postgresql', 'POSTGRES'), ('oracle', 'ORACLE'), ('duckdb', 'DUCKDB'), ('rabbitmq', 'RABBITMQ'),
         ('docker', 'DOCKER'), ('kubernetes', 'K8S'), ('googlecloud', 'GCP'), ('githubactions', 'ACTIONS'), ('keycloak', 'KEYCLOAK'))


def inventory(T, src):
    per, tile, gap, top = 10, 96, 14, 92
    rows = (len(ICONS) + per - 1) // per
    H = top + rows * (tile + 34 + gap) + 30
    x0 = (W - (per * tile + (per - 1) * gap)) / 2
    out = []
    for i, (slug, label) in enumerate(ICONS):
        r, c = divmod(i, per)
        x, y = x0 + c * (tile + gap), top + r * (tile + 34 + gap)
        path = re.search(r'<path d="([^"]+)"', (src / 'icons' / f'{slug}.svg').read_text()).group(1)
        out.append(f'<g class="tl" style="animation-delay:-{(i*0.37) % 3:.2f}s">'
                   f'<rect x="{x}" y="{y}" width="{tile}" height="{tile}" fill="{T["bg"]}" stroke="{T["mid"]}" stroke-width="2"/>'
                   f'<g transform="translate({x+24} {y+24}) scale(2)" fill="{T["hi"]}"><path d="{path}"/></g></g>'
                   f'<text class="v" x="{x+tile/2}" y="{y+tile+24}" font-size="22" fill="{T["mid"]}" text-anchor="middle">{label}</text>')
    css = '.tl{animation:pulse 3s ease-in-out infinite}@keyframes pulse{50%{opacity:.7}}'
    return svg(T, H, title(T, 'INVENTORY', f'ITEMS {len(ICONS):02d}/{len(ICONS):02d}') + ''.join(out), css)


PIECES = {
    'I': [(0, 0), (0, 1), (0, 2), (0, 3)], 'O': [(0, 0), (0, 1), (1, 0), (1, 1)],
    'T': [(0, 0), (0, 1), (0, 2), (1, 1)], 'S': [(0, 1), (0, 2), (1, 0), (1, 1)],
    'Z': [(0, 0), (0, 1), (1, 1), (1, 2)], 'J': [(0, 0), (1, 0), (1, 1), (1, 2)],
    'L': [(0, 2), (1, 0), (1, 1), (1, 2)],
}


def rotations(cells):
    out, cur = [], cells
    for _ in range(4):
        mr, mc = min(r for r, _ in cur), min(c for _, c in cur)
        norm = tuple(sorted((r - mr, c - mc) for r, c in cur))
        if norm not in out:
            out.append(norm)
        cur = [(c, -r) for r, c in cur]
    return out


def tetris_plan(rng, cols, rows, n_pieces):
    """Joga Tetris com uma heurística simples e devolve, peça a peça, onde cada uma caiu e quais linhas fechou."""
    board = [[False] * cols for _ in range(rows)]

    def land(shape, x):
        r = -4
        while all(0 <= x + c < cols and r + 1 + dr < rows and (r + 1 + dr < 0 or not board[r + 1 + dr][x + c]) for dr, c in shape):
            r += 1
        return r

    def score(b, cleared):
        hs = []
        holes = 0
        for c in range(cols):
            col = [b[r][c] for r in range(rows)]
            top = next((i for i, v in enumerate(col) if v), rows)
            hs.append(rows - top)
            holes += sum(1 for v in col[top:] if not v)
        bump = sum(abs(hs[i] - hs[i + 1]) for i in range(cols - 1))
        return -0.51 * sum(hs) + 0.76 * cleared - 0.36 * holes - 0.18 * bump

    plan = []
    for _ in range(n_pieces):
        kind = rng.choice('IOTSZJL')
        best = None
        for shape in rotations(PIECES[kind]):
            w = max(c for _, c in shape) + 1
            for x in range(cols - w + 1):
                r = land(shape, x)
                if any(r + dr < 0 for dr, _ in shape):
                    continue
                b = [row[:] for row in board]
                for dr, c in shape:
                    b[r + dr][x + c] = True
                full = [i for i in range(rows) if all(b[i])]
                s = score([[False] * cols for _ in full] + [row for i, row in enumerate(b) if i not in full], len(full))
                if best is None or s > best[0]:
                    best = (s, shape, x, r, full)
        if best is None:
            break
        _, shape, x, r, full = best
        for dr, c in shape:
            board[r + dr][x + c] = True
        if full:
            board = [[False] * cols for _ in full] + [row for i, row in enumerate(board) if i not in full]
        plan.append((shape, x, r, full))
        if max((rows - i for i in range(rows) if any(board[i])), default=0) > rows - 5:
            break
    return plan


def discrete(attr, pairs, total):
    """<animate> discreto a partir de pares (tick, valor), com o primeiro par no tick 0."""
    keys = ';'.join(f'{t / total:.5f}' for t, _ in pairs)
    vals = ';'.join(str(v) for _, v in pairs)
    return f'<animate attributeName="{attr}" calcMode="discrete" keyTimes="{keys}" values="{vals}" dur="{total * TICK:.2f}s" repeatCount="indefinite"/>'


TICK = 0.055


def pipeline(T, cal, rng):
    """Dados brutos caem, o Tetris organiza em linhas, cada linha fechada grava colunas na tabela de contribuições."""
    cols, rows, cs = 8, 16, 20
    H = 96 + rows * cs + 64
    wx, wy = 300, 96
    plan = tetris_plan(rng, cols, rows, 60)
    # Linha do tempo: cada peça cai uma linha por tick; linhas cheias piscam 6 ticks antes de sumir.
    blocks = []  # (col, [(tick, row|None)], flash_ticks)
    board = {}  # (row, col) -> índice do bloco
    t = 0
    clears = []
    for i, (shape, x, r, full) in enumerate(plan):
        ids = []
        for dr, c in shape:
            blocks.append({'col': x + c, 'track': [], 'flash': [], 'shade': i % 2})
            ids.append((len(blocks) - 1, dr))
        start = -2
        for step in range(start, r + 1):
            for bi, dr in ids:
                blocks[bi]['track'].append((t, step + dr))
            t += 1
        for bi, dr in ids:
            board[(r + dr, blocks[bi]['col'])] = bi
        if full:
            for k in range(6):
                for (rr, _), bi in board.items():
                    if rr in full:
                        blocks[bi]['flash'].append((t + k, 0 if k % 2 == 0 else 1))
            t += 6
            new = {}
            for (rr, cc), bi in board.items():
                if rr in full:
                    blocks[bi]['track'].append((t, None))
                else:
                    shift = sum(1 for f in full if f > rr)
                    if shift:
                        blocks[bi]['track'].append((t, rr + shift))
                    new[(rr + shift, cc)] = bi
            board = new
            clears.append((t, len(full)))
        t += 1
    hold = 50
    for bi in board.values():
        blocks[bi]['flash'] += [(t + k, 0 if k % 2 == 0 else 1) for k in range(8)]
        blocks[bi]['track'].append((t + 8, None))
    total = t + 8 + hold
    out = []
    for b in blocks:
        track = b['track']
        first = track[0][0]
        ys = [(0, -100)] + [(tt, -100 if rr is None or rr < 0 else wy + rr * cs) for tt, rr in track]
        ys = [p for i, p in enumerate(ys) if i == 0 or p[1] != ys[i - 1][1]]
        if ys[1][0] == 0:
            ys = ys[1:]
        op = [(0, 0), (first, 1)] + b['flash']
        op.sort()
        dedup = []
        for p in op:
            if dedup and dedup[-1][0] == p[0]:
                dedup[-1] = p
            else:
                dedup.append(p)
        fill = T['hi'] if b['shade'] else T['mid']
        out.append(f'<rect x="{wx + b["col"] * cs + 1}" y="-100" width="{cs-2}" height="{cs-2}" fill="{fill}">'
                   f'{discrete("y", ys, total)}{discrete("opacity", dedup, total)}</rect>')
    well = (f'<rect x="{wx-4}" y="{wy-4}" width="{cols*cs+8}" height="{rows*cs+8}" fill="none" stroke="{T["mid"]}" stroke-width="2"/>'
            + ''.join(f'<line x1="{wx}" x2="{wx+cols*cs}" y1="{wy+i*cs}" y2="{wy+i*cs}" stroke="{T["dim"]}" stroke-width="1"/>' for i in range(1, rows)))
    # Enxurrada de dados brutos caindo no funil, à esquerda.
    rain = ''.join(
        f'<rect class="rn" x="{rng.randint(60, 240)}" y="{wy}" width="{rng.choice([3, 4, 6])}" height="{rng.choice([3, 4, 6, 10])}" fill="{rng.choice([T["mid"], T["hi"], T["dim"]])}" '
        f'style="animation-duration:{rng.uniform(1.2, 2.6):.2f}s;animation-delay:-{rng.uniform(0, 2.6):.2f}s"/>'
        for _ in range(70))
    funnel = f'<text class="t" x="258" y="{wy+110}" font-size="14" fill="{T["mid"]}">▶</text>'
    # Tabela de saída: o calendário de contribuições, revelado aos poucos conforme as linhas fecham.
    weeks = cal['weeks']
    gcs, gg = 8, 2
    gx, gy = 600, 150
    levels = {'NONE': 0, 'FIRST_QUARTILE': 1, 'SECOND_QUARTILE': 2, 'THIRD_QUARTILE': 3, 'FOURTH_QUARTILE': 4}
    reveal = []
    done = 0
    for k, (tt, n) in enumerate(clears):
        upto = round(len(weeks) * (k + 1) / len(clears))
        reveal += [(w, tt) for w in range(done, upto)]
        done = upto
    grid = []
    for w, tt in reveal:
        cells = ''.join(
            f'<rect x="{gx + w*(gcs+gg)}" y="{gy + d["weekday"]*(gcs+gg)}" width="{gcs}" height="{gcs}" '
            f'fill="{[T["dim"], T["mid"], T["mid"], T["hi"], T["hi"]][levels[d["contributionLevel"]]]}" opacity="{[1, .55, 1, .75, 1][levels[d["contributionLevel"]]]}"/>'
            for d in weeks[w]['contributionDays'])
        grid.append(f'<g opacity="0">{discrete("opacity", [(0, 0), (tt, 1), (total - hold // 2, 0)], total)}{cells}</g>')
    empty = ''.join(f'<rect x="{gx + w*(gcs+gg)}" y="{gy + d*(gcs+gg)}" width="{gcs}" height="{gcs}" fill="none" stroke="{T["dim"]}" stroke-width="1"/>' for w in range(len(weeks)) for d in range(7))
    # Contador de linhas carregadas.
    counter, acc = [], 0
    marks = [(0, 0)]
    for tt, n in clears:
        acc += n
        marks.append((tt, acc))
    for i, (tt, v) in enumerate(marks):
        end = marks[i + 1][0] if i + 1 < len(marks) else total
        pairs = [(0, 0), (tt, 1), (end, 0)] if tt else [(0, 1), (end, 0)]
        counter.append(f'<text class="t" x="{gx}" y="{gy+108}" font-size="12" fill="{T["hi"]}" opacity="0">{discrete("opacity", pairs, total)}ROWS LOADED {v:04d}</text>')
    css = f'.rn{{animation-name:rn;animation-timing-function:linear;animation-iteration-count:infinite}}@keyframes rn{{to{{transform:translateY({rows*cs-150}px)}}}}'
    year = weeks[-1]['contributionDays'][0]['date'][:4]
    body = f"""{title(T, 'DATA TETRIS', f'SCORE {cal["totalContributions"]:06d}')}
<text class="t" x="60" y="{wy+14}" font-size="10" fill="{T['mid']}">RAW DATA ▼</text>{rain}{funnel}
{well}<g>{''.join(out)}</g>
<text class="t" x="{wx + cols*cs/2}" y="{wy + rows*cs + 32}" font-size="10" fill="{T['mid']}" text-anchor="middle">CLEAN ROWS</text>
<text class="t" x="{wx + cols*cs + 30}" y="{gy + 30}" font-size="14" fill="{T['mid']}">▶</text>
<text class="t" x="{gx}" y="{gy-22}" font-size="10" fill="{T['mid']}">TABLE contributions_{year}</text>
{empty}{''.join(grid)}{''.join(counter)}
<text class="v" x="{gx}" y="{gy+150}" font-size="22" fill="{T['mid']}">A ENXURRADA CHEGA BAGUNÇADA E SAI EM LINHAS.</text>
<text class="v" x="{gx}" y="{gy+176}" font-size="22" fill="{T['mid']}">CADA QUADRADO DA TABELA É UM DIA COM CONTRIBUIÇÕES.</text>"""
    return svg(T, H, body, css)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--calendar', required=True)
    ap.add_argument('--src', default='src')
    ap.add_argument('--out', default='assets')
    a = ap.parse_args()
    src, out = pathlib.Path(a.src), pathlib.Path(a.out)
    out.mkdir(parents=True, exist_ok=True)
    cal = json.loads(pathlib.Path(a.calendar).read_text())['data']['user']['contributionsCollection']['contributionCalendar']
    T = dict(PALETTE, fonts=font_css(src))
    (out / 'header.svg').write_text(header(T, cal['totalContributions'], random.Random(7)))
    (out / 'player.svg').write_text(player(T, src))
    (out / 'inventory.svg').write_text(inventory(T, src))
    (out / 'pipeline.svg').write_text(pipeline(T, cal, random.Random(11)))


if __name__ == '__main__':
    main()
