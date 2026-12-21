document.addEventListener('DOMContentLoaded', function () {
	fetch('/api/dashboard/charts')
		.then(function (r) { return r.json(); })
		.then(function (data) {
			var statusCtx = document.getElementById('statusChart');
			if (!statusCtx) return;
			new Chart(statusCtx.getContext('2d'), {
				type: 'doughnut',
				data: data.statusChart || [],
				options: {
					responsive: true,
					plugins: { title: { display: true, text: 'Distribusi Status Lamaran' } }
				}
			});
		})
		.catch(function (e) { console.error('gagal memuat chart', e); });
});
