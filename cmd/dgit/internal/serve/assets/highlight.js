function initHash(hash) {
	const table = document.querySelector("pre code table");
	if (!table) return;

	for (const row of table.querySelectorAll("tr.highlight")) {
		row.classList.remove("highlight");
	}

	const match = /^#L([1-9]\d*)(?:-L([1-9]\d*))?$/.exec(hash);
	if (!match) return;
	const first = Number(match[1]);
	const last = Number(match[2] || match[1]);
	if (first > last || last > table.rows.length) return;

	for (let line = first; line <= last; line++) {
		table.rows[line - 1].classList.add("highlight");
	}

	// A single line has a matching fragment target. A range does not.
	if (match[2]) table.rows[first - 1].scrollIntoView();
}

window.addEventListener("hashchange", () => initHash(window.location.hash));
