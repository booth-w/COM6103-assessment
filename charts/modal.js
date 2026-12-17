(() => {
	let modal;
	let modalChart;

	function closeModal() {
		if (!modal) return;
		if (modalChart) {
			modalChart.dispose();
			modalChart = null;
		}
		modal.remove();
		modal = null;
		document.body.classList.remove("chart-modal-open");
	}

	function openModal(chartElement) {
		const sourceChart = echarts.getInstanceByDom(chartElement);
		if (!sourceChart) return;

		closeModal();
		modal = document.createElement("div");
		modal.className = "chart-modal";
		modal.setAttribute("role", "dialog");
		modal.setAttribute("aria-modal", "true");

		const panel = document.createElement("div");
		panel.className = "chart-modal__panel";
		const toolbar = document.createElement("div");
		toolbar.className = "chart-modal__toolbar";

		const title = document.createElement("span");
		const titleOption = sourceChart.getOption().title;
		title.textContent = titleOption && titleOption[0] && titleOption[0].text
			? titleOption[0].text
			: "Chart";

		const closeButton = document.createElement("button");
		closeButton.className = "chart-modal__close";
		closeButton.type = "button";
		closeButton.textContent = "Close";
		closeButton.setAttribute("aria-label", "Close expanded chart");
		closeButton.addEventListener("click", closeModal);

		const modalChartElement = document.createElement("div");
		modalChartElement.className = "chart-modal__chart";
		toolbar.append(title, closeButton);
		panel.append(toolbar, modalChartElement);
		modal.append(panel);
		modal.addEventListener("click", (event) => {
			if (event.target === modal) closeModal();
		});
		document.body.append(modal);
		document.body.classList.add("chart-modal-open");

		modalChart = echarts.init(modalChartElement);
		modalChart.setOption(sourceChart.getOption(), true);
		closeButton.focus();
	}

	document.addEventListener("click", (event) => {
		const chartElement = event.target.closest(".box .container .item");
		if (chartElement) openModal(chartElement);
	});

	document.addEventListener("keydown", (event) => {
		if (event.key === "Escape") closeModal();
	});

	window.addEventListener("resize", () => {
		if (modalChart) modalChart.resize();
	});
})();
