/* =========================================================================
   admin-ux.js — بهبودهای UX سراسری ادمین
   ۱) breadcrumb یکپارچه بر اساس مسیر صفحه
   ۲) راهنمای گام‌به‌گام (فقط در داشبورد، با قابلیت بستن)
   ========================================================================= */
(function () {
    'use strict';

    var LABELS = {
        '/admins/products': 'محصولات',
        '/admins/categories': 'دسته‌بندی‌ها',
        '/admins/brands': 'برندها',
        '/admins/attributes': 'ویژگی‌ها',
        '/admins/attribute-values': 'مقادیر ویژگی',
        '/admins/customers': 'مشتریان',
        '/admins/orders': 'سفارش‌ها',
        '/admins/fees': 'هزینه‌های سفارش',
        '/admins/banners': 'بنرها',
        '/admins/site-banners': 'بنرهای سایت',
        '/admins/sliders': 'اسلایدر محصولات',
        '/admins/monitoring': 'مدیریت صف‌ها'
    };

    var GUIDE_STEPS = [
        { label: 'ساخت دسته‌بندی', href: '/admins/categories', icon: 'fa-sitemap' },
        { label: 'افزودن برند', href: '/admins/brands', icon: 'fa-tags' },
        { label: 'تعریف ویژگی', href: '/admins/attributes', icon: 'fa-sliders' },
        { label: 'افزودن محصول', href: '/admins/products/create', icon: 'fa-cube' },
        { label: 'مدیریت سفارش‌ها', href: '/admins/orders', icon: 'fa-shopping-bag' }
    ];

    function resolveTrail(path) {
        if (path === '/admins/home' || path.indexOf('/admins/home') === 0) {
            return ['داشبورد'];
        }

        // special: fees sub-pages
        if (path.indexOf('/admins/fees/') === 0) {
            var kind = path.split('/')[3];
            var kindLabel = kind === 'packaging' ? 'هزینه بسته‌بندی' : 'هزینه ارسال';
            return ['داشبورد', 'هزینه‌های سفارش', kindLabel];
        }

        // special: attribute value show page
        if (path.indexOf('/admins/attribute/values/') === 0) {
            return ['داشبورد', 'ویژگی‌ها', 'جزئیات مقادیر'];
        }

        var base = '';
        Object.keys(LABELS).forEach(function (key) {
            if (path === key || path.indexOf(key + '/') === 0) {
                if (key.length > base.length) base = key;
            }
        });

        if (!base) return ['داشبورد'];

        var label = LABELS[base];
        var rest = path.slice(base.length);

        if (rest === '/create' || rest.indexOf('/create') === 0) {
            return ['داشبورد', label, 'افزودن'];
        }
        if (/\/edit$/.test(rest)) {
            return ['داشبورد', label, 'ویرایش'];
        }
        if (/\/\d+\/products$/.test(rest)) {
            return ['داشبورد', label, 'محصولات'];
        }
        if (/\/\d+$/.test(rest) || /\/\d+\//.test(rest)) {
            return ['داشبورد', label, 'جزئیات'];
        }
        return ['داشبورد', label];
    }

    function buildBreadcrumb() {
        var header = document.querySelector('.content-header .container-fluid');
        if (!header || header.querySelector('.ux-breadcrumb')) return;

        var trail = resolveTrail(window.location.pathname);
        if (trail.length <= 1 && window.location.pathname !== '/admins/home') {
            // still show home for unknown pages
        }

        var nav = document.createElement('nav');
        nav.className = 'ux-breadcrumb';
        nav.setAttribute('aria-label', 'breadcrumb');

        var ol = document.createElement('ol');
        ol.className = 'breadcrumb';

        trail.forEach(function (label, i) {
            var li = document.createElement('li');
            li.className = 'breadcrumb-item' + (i === trail.length - 1 ? ' active' : '');
            if (i === 0) {
                var a = document.createElement('a');
                a.href = '/admins/home';
                a.textContent = label;
                li.appendChild(a);
            } else {
                li.textContent = label;
            }
            ol.appendChild(li);
        });

        nav.appendChild(ol);
        header.insertBefore(nav, header.firstChild);
    }

    function buildGuide() {
        if (window.location.pathname !== '/admins/home') return;

        var content = document.querySelector('.content .container-fluid');
        if (!content || content.querySelector('.ux-guide')) return;

        var card = document.createElement('div');
        card.className = 'card ux-guide';

        var stepsHtml = GUIDE_STEPS.map(function (s) {
            return '<a href="' + s.href + '" class="ux-guide-step">' +
                '<span class="ux-guide-step-icon"><i class="fa ' + s.icon + '"></i></span>' +
                '<span>' + s.label + '</span>' +
                '<i class="fa fa-angle-left ux-guide-step-arrow"></i>' +
                '</a>';
        }).join('');

        card.innerHTML =
            '<div class="card-body">' +
            '<div class="d-flex align-items-center mb-3">' +
            '<h3 class="card-title mb-0"><i class="fa fa-magic text-primary ml-2"></i>شروع سریع</h3>' +
            '</div>' +
            '<p class="text-muted mb-3">برای راه‌اندازی فروشگاه، این مراحل را به ترتیب انجام دهید:</p>' +
            '<div class="ux-guide-steps">' + stepsHtml + '</div>' +
            '</div>';

        content.insertBefore(card, content.firstChild);
    }

    function init() {
        buildBreadcrumb();
        buildGuide();
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }
})();