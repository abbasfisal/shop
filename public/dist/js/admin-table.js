/* =========================================================================
   admin-table.js — pagination سمت کلاینت با تعداد قابل انتخاب
   روی هر جدول با کلاس .js-paginate اعمال می‌شود.
   ========================================================================= */
(function () {
    'use strict';

    var DEFAULT_PAGE_SIZE = 10;
    var PAGE_SIZES = [5, 10, 25, 50, 100];

    function buildPager(table) {
        var tbody = table.tBodies[0];
        if (!tbody) return;
        var rows = Array.prototype.slice.call(tbody.rows);
        if (rows.length === 0) return;

        var state = { page: 1, size: DEFAULT_PAGE_SIZE };

        // ----- toolbar -----
        var toolbar = document.createElement('div');
        toolbar.className = 'table-pager';

        var sizeWrap = document.createElement('div');
        sizeWrap.className = 'table-pager-size';
        var sizeLabel = document.createElement('label');
        sizeLabel.textContent = 'تعداد در صفحه:';
        var sizeSelect = document.createElement('select');
        sizeSelect.className = 'form-control form-control-sm page-size-select';
        PAGE_SIZES.forEach(function (n) {
            var opt = document.createElement('option');
            opt.value = String(n);
            opt.textContent = String(n);
            if (n === state.size) opt.selected = true;
            sizeSelect.appendChild(opt);
        });
        sizeWrap.appendChild(sizeLabel);
        sizeWrap.appendChild(sizeSelect);

        var nav = document.createElement('div');
        nav.className = 'table-pager-nav';

        var prev = document.createElement('button');
        prev.type = 'button';
        prev.className = 'btn btn-sm btn-outline-secondary page-prev';
        prev.innerHTML = '<i class="fa fa-angle-right"></i>';

        var info = document.createElement('span');
        info.className = 'table-pager-info';

        var next = document.createElement('button');
        next.type = 'button';
        next.className = 'btn btn-sm btn-outline-secondary page-next';
        next.innerHTML = '<i class="fa fa-angle-left"></i>';

        nav.appendChild(prev);
        nav.appendChild(info);
        nav.appendChild(next);

        toolbar.appendChild(sizeWrap);
        toolbar.appendChild(nav);

        // insert toolbar right after the table
        table.parentNode.insertBefore(toolbar, table.nextSibling);

        function pageCount() {
            return Math.max(1, Math.ceil(rows.length / state.size));
        }

        function render() {
            var total = pageCount();
            if (state.page > total) state.page = total;
            if (state.page < 1) state.page = 1;

            var start = (state.page - 1) * state.size;
            var end = start + state.size;

            rows.forEach(function (row, i) {
                row.style.display = (i >= start && i < end) ? '' : 'none';
            });

            info.textContent = state.page + ' / ' + total +
                ' — مجموع ' + rows.length + ' رکورد';

            prev.disabled = state.page <= 1;
            next.disabled = state.page >= total;
        }

        sizeSelect.addEventListener('change', function () {
            state.size = parseInt(sizeSelect.value, 10) || DEFAULT_PAGE_SIZE;
            state.page = 1;
            render();
        });
        prev.addEventListener('click', function () {
            state.page -= 1;
            render();
        });
        next.addEventListener('click', function () {
            state.page += 1;
            render();
        });

        render();
    }

    function init() {
        var tables = document.querySelectorAll('table.js-paginate');
        Array.prototype.forEach.call(tables, buildPager);
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }
})();