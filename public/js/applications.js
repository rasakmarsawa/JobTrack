document.addEventListener('DOMContentLoaded', function () {
	var table = $('#applications-table').DataTable({
		processing: true,
		serverSide: true,
		ajax: {
			url: '/api/applications',
			type: 'GET'
		},
		columns: [
			{ data: 'company_name' },
			{ data: 'job_title' },
			{ data: 'platform' },
			{ data: 'status', render: function (d) {
				var colors = { Wishlist: 'secondary', Applied: 'info', Screening: 'primary', Assessment: 'primary', 'Interview HR': 'warning', 'Interview User': 'warning', Offer: 'success', Rejected: 'danger', Withdrawn: 'dark', Ghosted: 'dark' };
				return '<span class="badge badge-' + (colors[d] || 'secondary') + '">' + d + '</span>';
			}},
			{ data: 'salary_min', render: function (d) { return d ? 'Rp ' + d.toLocaleString() : '-'; } },
			{ data: 'applied_date' },
			{ data: 'id', render: function (id, data, type) {
				if (type !== 'display') return id;
				return '<button class="btn btn-sm btn-info" onclick="openDetail(\'' + id + '\')">Detail</button> ' +
					'<button class="btn btn-sm btn-warning" onclick="openEdit(\'' + id + '\')">Edit</button> ' +
					'<button class="btn btn-sm btn-danger" onclick="removeApplication(\'' + id + '\')">Hapus</button>';
			}}
		],
		order: [[0, 'asc']]
	});

	$('#filter-status').on('change', function () {
		table.column(3).search(this.value).draw();
	});
	$('#filter-platform').on('input', function () {
		table.column(2).search(this.value).draw();
	});

	window.openDetail = function (id) {
		htmx.ajax('GET', '/applications/' + id, { target: '#modal-body', swap: 'innerHTML' })
			.then(function () { new bootstrap.Modal(document.getElementById('modal')).show(); });
	};
	window.openEdit = function (id) {
		htmx.ajax('GET', '/applications/' + id + '/edit', { target: '#modal-body', swap: 'innerHTML' })
			.then(function () { new bootstrap.Modal(document.getElementById('modal')).show(); });
	};
	window.removeApplication = function (id) {
		if (!confirm('Hapus lamaran ini?')) return;
		htmx.ajax('DELETE', '/applications/' + id)
			.then(function () { table.ajax.reload(null, false); });
	};

	document.body.addEventListener('htmx:afterRequest', function (evt) {
		if (evt.detail.xhr && evt.detail.xhr.getResponseHeader && evt.detail.xhr.getResponseHeader('HX-Trigger')) {
			var triggers = evt.detail.xhr.getResponseHeader('HX-Trigger');
			if (triggers.indexOf('refreshTable') !== -1) {
				table.ajax.reload(null, false);
			}
			if (triggers.indexOf('closeModal') !== -1) {
				var modal = bootstrap.Modal.getInstance(document.getElementById('modal'));
				if (modal) modal.hide();
			}
			if (triggers.indexOf('notifyStatus') !== -1) {
				table.ajax.reload(null, false);
			}
		}
	});
});
