(() => {
	const notes = [
		"Ranks the ten most-played opening moves in the Lichess Explorer result. A high count means popular, not necessarily strong.",
		"Ranks the ten most-played moves in the Masters database. This is a historical sample of games played by chess Grand Masters, not the full Lichess player population.",
		"Shows White wins, Black wins, and draws as percentages for the ten most-played Lichess moves. These are associations, not evidence that a move causes an outcome.",
		"Shows White wins, Black wins, and draws as percentages for the ten most-played Masters moves. These are associations, not evidence that a move causes an outcome.",
		"Shows each time control's share of the Lichess Explorer game total. It describes the composition of this dataset, not the number of unique players.",
		"Shows monthly game volume in the Lichess opening-history data. The shaded period marks the approximate COVID-19 lockdown window; timing alone cannot establish its effect.",
		"Shows observed likelyhood of White wins for each White-Black Elo pairing. Draws count among all games but not as White wins; cells with fewer than 30 games are hidden, and the rate is descriptive rather than a forecast.",
		"Shows how many games support each Elo pairing. Cells with fewer than 30 games are hidden. The heatmap describes the dataset composition, not the number of unique players.",
	];

	function addNotes() {
		const containers = document.querySelectorAll("body > .box > .container");
		containers.forEach((container, index) => {
			if (!notes[index]) return;
			const note = document.createElement("p");
			note.className = "chart-note";
			note.textContent = notes[index];
			container.append(note);
		});
	}

	if (document.readyState === "loading") {
		document.addEventListener("DOMContentLoaded", addNotes, { once: true });
	} else {
		addNotes();
	}
})();
