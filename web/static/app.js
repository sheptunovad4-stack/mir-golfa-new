"use strict";

/* Все данные берутся из JSON API нашего Go-сервера (а он читает SQLite).
   Страница одна; разделы переключаются через адрес вида #/tournaments, #/players/1. */

const content = document.getElementById("content");

const STATUS = { planned: "Запланирован", ongoing: "Идёт", canceled: "Отменён" };
const TYPE = { club: "Клубный", regional: "Региональный" };

// Защита от «гонки»: если пользователь успел перейти на другой раздел,
// устаревший ответ сервера не должен перерисовать страницу.
let renderId = 0;

/* ───── Вспомогательные функции ───── */

// Создаёт элемент; текст вставляется через textContent, поэтому HTML из данных не исполняется.
function el(tag, props = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    if (key === "text") node.textContent = value;
    else if (key === "class") node.className = value;
    else node.setAttribute(key, value);
  }
  for (const child of children) if (child) node.append(child);
  return node;
}

async function getJSON(url) {
  const response = await fetch(url);
  if (!response.ok) throw new Error("Не удалось загрузить данные (" + response.status + ")");
  return response.json();
}

function showLoading() {
  content.replaceChildren(el("div", { class: "state", text: "Загрузка…" }));
}

function showEmpty(text = "Нет записей") {
  return el("div", { class: "state", text });
}

function showError(error, retry) {
  const button = el("button", { type: "button", text: "Повторить" });
  button.addEventListener("click", retry);
  content.replaceChildren(
    el("div", { class: "state error" }, el("div", { text: "Ошибка загрузки: " + error.message }), button)
  );
}

function formatDate(iso) {
  if (!iso) return "—";
  const [y, m, d] = iso.slice(0, 10).split("-");
  return d + "." + m + "." + y;
}

function dateRange(start, end) {
  return start === end || !end ? formatDate(start) : formatDate(start) + " — " + formatDate(end);
}

function statusTag(status) {
  return el("span", { class: "tag " + status, text: STATUS[status] || status });
}

// Поле поиска: фильтрует уже загруженный список на JavaScript, без перезагрузки страницы.
function searchBox(placeholder, onInput, extra) {
  const input = el("input", { type: "search", placeholder, "aria-label": placeholder });
  input.addEventListener("input", () => onInput(input.value.trim().toLowerCase()));
  return el("div", { class: "toolbar" }, input, extra);
}

function table(headers, rows) {
  const head = el("tr", {}, ...headers.map(([title, cls]) => el("th", { class: cls || "", text: title })));
  const body = rows.map(cells =>
    el("tr", {}, ...cells.map(([value, cls]) => el("td", { class: cls || "", text: String(value) }))));
  return el("div", { class: "table-wrap" }, el("table", {}, el("thead", {}, head), el("tbody", {}, ...body)));
}

// Разница с паром: -1 — лучше пара, +2 — хуже.
function toPar(value) {
  return value > 0 ? "+" + value : String(value);
}

function toParClass(value) {
  return "num " + (value < 0 ? "under" : value > 0 ? "over" : "");
}

/* ───── Раздел «Турниры» ───── */

async function viewTournaments(id) {
  showLoading();
  const items = await getJSON("/api/tournaments/details"); // JOIN: турниры + площадки + страны
  if (id !== renderId) return;

  const status = el("select", { "aria-label": "Статус" },
    el("option", { value: "", text: "Все статусы" }),
    ...Object.entries(STATUS).map(([value, text]) => el("option", { value, text })));
  const list = el("div");
  let query = "";

  function draw() {
    const rows = items.filter(t =>
      (!status.value || t.status === status.value) &&
      (t.title + " " + t.venue + " " + t.city + " " + t.country).toLowerCase().includes(query));
    list.replaceChildren(rows.length
      ? el("div", { class: "cards" }, ...rows.map(t =>
          el("a", { class: "card", href: "#/tournaments/" + t.id },
            statusTag(t.status),
            el("h3", { text: t.title }),
            el("p", { text: dateRange(t.start_date, t.end_date) }),
            el("p", { text: t.venue + " · " + t.city + ", " + t.country }),
            el("p", { class: "more", text: "Подробнее →" }))))
      : showEmpty("Ничего не найдено"));
  }

  status.addEventListener("change", draw);
  content.replaceChildren(
    el("h1", { text: "Турниры" }),
    searchBox("Поиск по названию, городу, стране…", q => { query = q; draw(); }, status),
    list);
  draw();
}

async function viewTournament(id, tournamentId) {
  showLoading();
  // Три запроса к API, каждый из них — JOIN нескольких таблиц.
  const [all, players, results] = await Promise.all([
    getJSON("/api/tournaments/details"),
    getJSON("/api/tournaments/" + tournamentId + "/players"),
    getJSON("/api/tournaments/" + tournamentId + "/results"),
  ]);
  if (id !== renderId) return;

  const t = all.find(x => String(x.id) === String(tournamentId));
  if (!t) {
    content.replaceChildren(backLink("#/tournaments", "← Все турниры"), showEmpty("Турнир не найден"));
    return;
  }

  const fact = (name, value) => [el("dt", { text: name }), el("dd", { text: value })];
  content.replaceChildren(
    backLink("#/tournaments", "← Все турниры"),
    el("h1", { text: t.title }),
    el("div", { class: "card" },
      el("dl", { class: "facts" },
        ...fact("Даты", dateRange(t.start_date, t.end_date)),
        ...fact("Площадка", t.venue),
        ...fact("Город", t.city + ", " + t.country),
        ...fact("Тип", TYPE[t.type] || t.type)),
      statusTag(t.status)),
    el("h2", { text: "Участники" }),
    players.length
      ? table([["Игрок"], ["Категория"], ["Гандикап", "num"]],
          players.map(p => [[p.player], [p.category || "—"], [p.handicap, "num"]]))
      : showEmpty("Участники пока не добавлены"),
    el("h2", { text: "Результаты по раундам" }),
    results.length
      ? table([["Игрок"], ["Раунд", "num"], ["Удары", "num"], ["К пару", "num"]],
          results.map(r => [[r.player], [r.round_number, "num"], [r.total_score, "num"],
                            [toPar(r.score_to_par), toParClass(r.score_to_par)]]))
      : showEmpty("Результатов пока нет"));
}

/* ───── Раздел «Игроки» ───── */

async function viewPlayers(id) {
  showLoading();
  const items = await getJSON("/api/players/stats"); // JOIN + GROUP BY
  if (id !== renderId) return;

  const list = el("div");
  function draw(query) {
    const rows = items.filter(p => p.player.toLowerCase().includes(query));
    list.replaceChildren(rows.length
      ? table([["Игрок"], ["Турниры", "num"], ["Раунды", "num"], ["Средний счёт", "num"], ["Лучший", "num"]],
          rows.map(p => [[p.player], [p.tournaments, "num"], [p.rounds, "num"],
                         [p.rounds ? p.avg_score : "—", "num"], [p.rounds ? p.best_score : "—", "num"]]))
      : showEmpty("Игроки не найдены"));
    // Имя игрока делаем ссылкой на его страницу.
    list.querySelectorAll("tbody tr").forEach((row, i) => {
      const cell = row.firstElementChild;
      cell.replaceChildren(el("a", { href: "#/players/" + rows[i].id, text: rows[i].player }));
    });
  }

  content.replaceChildren(
    el("h1", { text: "Игроки" }),
    searchBox("Поиск игрока…", draw),
    list);
  draw("");
}

async function viewPlayer(id, playerId) {
  showLoading();
  const [stats, holes] = await Promise.all([
    getJSON("/api/players/stats"),
    getJSON("/api/players/" + playerId + "/holes"), // JOIN пяти таблиц
  ]);
  if (id !== renderId) return;

  const p = stats.find(x => String(x.id) === String(playerId));
  if (!p) {
    content.replaceChildren(backLink("#/players", "← Все игроки"), showEmpty("Игрок не найден"));
    return;
  }

  content.replaceChildren(
    backLink("#/players", "← Все игроки"),
    el("h1", { text: p.player }),
    el("div", { class: "card" },
      el("dl", { class: "facts" },
        el("dt", { text: "Турниры" }), el("dd", { text: String(p.tournaments) }),
        el("dt", { text: "Раунды" }), el("dd", { text: String(p.rounds) }),
        el("dt", { text: "Средний счёт" }), el("dd", { text: p.rounds ? String(p.avg_score) : "—" }),
        el("dt", { text: "Лучший раунд" }), el("dd", { text: p.rounds ? String(p.best_score) : "—" }))),
    el("h2", { text: "Результаты по лункам" }),
    holes.length
      ? table([["Турнир"], ["Раунд", "num"], ["Лунка", "num"], ["Пар", "num"], ["Удары", "num"], ["К пару", "num"]],
          holes.map(h => [[h.tournament], [h.round_number, "num"], [h.hole_number, "num"], [h.par, "num"],
                          [h.shots, "num"], [toPar(h.to_par), toParClass(h.to_par)]]))
      : showEmpty("Результатов по лункам нет"));
}

/* ───── Раздел «Новости» ───── */

async function viewNews(id) {
  showLoading();
  const items = await getJSON("/api/news/with-tournament"); // JOIN: новости + турниры
  if (id !== renderId) return;

  const list = el("div");
  function draw(query) {
    const rows = items.filter(n => (n.title + " " + n.tournament).toLowerCase().includes(query));
    list.replaceChildren(rows.length
      ? el("div", { class: "cards" }, ...rows.map(n =>
          el("div", { class: "card" },
            el("span", { class: "tag", text: formatDate(n.published_at) }),
            el("h3", { text: n.title }),
            n.tournament ? el("p", { text: "Турнир: " + n.tournament }) : null)))
      : showEmpty());
  }
  content.replaceChildren(el("h1", { text: "Новости" }), searchBox("Поиск новостей…", draw), list);
  draw("");
}

function backLink(href, text) {
  return el("a", { class: "back", href, text });
}

/* ───── Маршрутизация ───── */

const routes = [
  [/^#\/tournaments\/(\d+)$/, (id, m) => viewTournament(id, m[1]), "tournaments"],
  [/^#\/tournaments$/, id => viewTournaments(id), "tournaments"],
  [/^#\/players\/(\d+)$/, (id, m) => viewPlayer(id, m[1]), "players"],
  [/^#\/players$/, id => viewPlayers(id), "players"],
  [/^#\/news$/, id => viewNews(id), "news"],
];

function render() {
  const hash = location.hash || "#/tournaments";
  const id = ++renderId;
  const route = routes.find(([pattern]) => pattern.test(hash));

  document.querySelectorAll(".menu a").forEach(a =>
    a.classList.toggle("active", !!route && a.dataset.section === route[2]));

  if (!route) {
    content.replaceChildren(showEmpty("Страница не найдена"));
    return;
  }
  const [pattern, view] = route;
  view(id, hash.match(pattern)).catch(error => {
    if (id === renderId) showError(error, render);
  });
  window.scrollTo(0, 0);
}

window.addEventListener("hashchange", render);
render();
