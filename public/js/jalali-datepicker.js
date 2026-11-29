/* =========================================================================
   Jalali (Shamsi) date picker — vanilla, dependency-free.
   Attaches to every <input class="jalali-date"> (also dynamically added ones).
   The input keeps a Gregorian "YYYY-MM-DD" value for the backend; the calendar
   shows the equivalent Jalali date in Persian.
   ========================================================================= */
(function () {
    'use strict';

    var MONTHS = ['فروردین', 'اردیبهشت', 'خرداد', 'تیر', 'مرداد', 'شهریور',
        'مهر', 'آبان', 'آذر', 'دی', 'بهمن', 'اسفند'];
    var WEEKDAYS = ['ش', 'ی', 'د', 'س', 'چ', 'پ', 'ج']; // شنبه..جمعه
    var PERSIAN_DIGITS = ['۰', '۱', '۲', '۳', '۴', '۵', '۶', '۷', '۸', '۹'];

    function div(a, b) { return ~~(a / b); }
    function mod(a, b) { return a - ~~(a / b) * b; }

    function jalCal(jy) {
        var breaks = [-61, 9, 38, 199, 426, 686, 756, 818, 1111, 1181, 1210, 1635, 2060, 2097, 2192, 2262, 2324, 2394, 2456, 3178];
        var bl = breaks.length, gy = jy + 621, leapJ = -14, jp = breaks[0], jm, jump, leap, leapG, march, n, i;
        if (jy < jp || jy >= breaks[bl - 1]) throw new Error('Invalid Jalaali year ' + jy);
        for (i = 1; i < bl; i += 1) {
            jm = breaks[i];
            jump = jm - jp;
            if (jy < jm) break;
            leapJ = leapJ + div(jump, 33) * 8 + div(mod(jump, 33), 4);
            jp = jm;
        }
        n = jy - jp;
        leapJ = leapJ + div(n, 33) * 8 + div(mod(n, 33) + 3, 4);
        if (mod(jump, 33) === 4 && jump - n === 4) leapJ += 1;
        leapG = div(gy, 4) - div((div(gy, 100) + 1) * 3, 4) - 150;
        march = 20 + leapJ - leapG;
        if (jump - n < 6) n = n - jump + div(jump + 4, 33) * 33;
        leap = mod(mod(n + 1, 33) - 1, 4);
        if (leap === -1) leap = 4;
        return { leap: leap, gy: gy, march: march };
    }

    function g2d(gy, gm, gd) {
        var d = div((gy + div(gm - 8, 6) + 100100) * 1461, 4) +
            div(153 * mod(gm + 9, 12) + 2, 5) + gd - 34840408;
        d = d - div(div(gy + 100100 + div(gm - 8, 6), 100) * 3, 4) + 752;
        return d;
    }

    function d2g(jdn) {
        var j = 4 * jdn + 139361631;
        j = j + div(div(4 * jdn + 183187720, 146097) * 3, 4) * 4 - 3908;
        var i = div(mod(j, 1461), 4) * 5 + 308;
        var gd = div(mod(i, 153), 5) + 1;
        var gm = mod(div(i, 153), 12) + 1;
        var gy = div(j, 1461) - 100100 + div(8 - gm, 6);
        return { gy: gy, gm: gm, gd: gd };
    }

    function j2d(jy, jm, jd) {
        var r = jalCal(jy);
        return g2d(r.gy, 3, r.march) + (jm - 1) * 31 - div(jm, 7) * (jm - 7) + jd - 1;
    }

    function d2j(jdn) {
        var gy = d2g(jdn).gy, jy = gy - 621, r = jalCal(jy);
        var jdn1f = g2d(gy, 3, r.march), jd, jm, k;
        k = jdn - jdn1f;
        if (k >= 0) {
            if (k <= 185) { jm = 1 + div(k, 31); jd = mod(k, 31) + 1; return { jy: jy, jm: jm, jd: jd }; }
            k -= 186;
        } else {
            jy -= 1; k += 179;
            if (r.leap === 1) k += 1;
        }
        jm = 7 + div(k, 30);
        jd = mod(k, 30) + 1;
        return { jy: jy, jm: jm, jd: jd };
    }

    function toJalali(gy, gm, gd) { return d2j(g2d(gy, gm, gd)); }
    function toGregorian(jy, jm, jd) { return d2g(j2d(jy, jm, jd)); }

    function pad(n) { return n < 10 ? '0' + n : '' + n; }
    function toFa(str) {
        return String(str).replace(/[0-9]/g, function (d) { return PERSIAN_DIGITS[+d]; });
    }
    function parseGregorian(value) {
        var m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(String(value || '').trim());
        if (!m) return null;
        var gy = +m[1], gm = +m[2], gd = +m[3];
        if (gm < 1 || gm > 12 || gd < 1 || gd > 31) return null;
        return { gy: gy, gm: gm, gd: gd };
    }
    function todayGregorian() {
        var d = new Date();
        return { gy: d.getFullYear(), gm: d.getMonth() + 1, gd: d.getDate() };
    }

    // ---- state ----
    var view = null;      // {jy, jm}
    var currentInput = null;
    var pop = null;

    function ensurePopover() {
        if (pop) return pop;
        pop = document.createElement('div');
        pop.className = 'jalali-pop';
        pop.setAttribute('role', 'dialog');
        document.body.appendChild(pop);
        document.addEventListener('mousedown', function (e) {
            if (pop && !pop.contains(e.target) && e.target !== currentInput) close();
        }, true);
        return pop;
    }

    function monthLength(jy, jm) {
        if (jm <= 6) return 31;
        if (jm <= 11) return 30;
        return jalCal(jy).leap === 1 ? 30 : 29;
    }

    function render() {
        var el = ensurePopover();
        var jy = view.jy, jm = view.jm;
        var sel = currentInput ? parseGregorian(currentInput.value) : null;
        var selJ = sel ? toJalali(sel.gy, sel.gm, sel.gd) : null;

        var html = '<div class="jalali-head">' +
            '<button type="button" class="jalali-nav" data-nav="prev-year" title="سال قبل">«</button>' +
            '<button type="button" class="jalali-nav" data-nav="prev" title="ماه قبل">‹</button>' +
            '<span class="jalali-title">' + toFa(MONTHS[jm - 1] + ' ' + jy) + '</span>' +
            '<button type="button" class="jalali-nav" data-nav="next" title="ماه بعد">›</button>' +
            '<button type="button" class="jalali-nav" data-nav="next-year" title="سال بعد">»</button>' +
            '</div>';

        html += '<div class="jalali-grid">';
        for (var w = 0; w < WEEKDAYS.length; w++) html += '<span class="jalali-wd">' + WEEKDAYS[w] + '</span>';

        // first weekday offset (Shanbe = 0)
        var firstJdn = j2d(jy, jm, 1);
        var firstG = d2g(firstJdn);
        var jsDay = new Date(firstG.gy, firstG.gm - 1, firstG.gd).getDay(); // 0=Sun..6=Sat
        var offset = (jsDay + 1) % 7; // convert to Shanbe-first
        var len = monthLength(jy, jm);
        for (var b = 0; b < offset; b++) html += '<span class="jalali-empty"></span>';
        for (var d = 1; d <= len; d++) {
            var isSel = selJ && selJ.jy === jy && selJ.jm === jm && selJ.jd === d;
            var g = toGregorian(jy, jm, d);
            var t = todayGregorian();
            var isToday = (g.gy === t.gy && g.gm === t.gm && g.gd === t.gd);
            html += '<button type="button" class="jalali-day' + (isSel ? ' is-sel' : '') + (isToday ? ' is-today' : '') +
                '" data-day="' + d + '">' + toFa(d) + '</button>';
        }
        html += '</div>';

        html += '<div class="jalali-foot">' +
            '<button type="button" class="jalali-btn" data-act="today">امروز</button>' +
            '<button type="button" class="jalali-btn jalali-clear" data-act="clear">پاک کردن</button>' +
            '</div>';

        el.innerHTML = html;
        positionPopover();
    }

    function positionPopover() {
        if (!pop || !currentInput) return;
        var r = currentInput.getBoundingClientRect();
        pop.style.top = (r.bottom + window.scrollY + 4) + 'px';
        // RTL: align right edge of popover with right edge of input
        pop.style.left = (r.right + window.scrollX - pop.offsetWidth) + 'px';
    }

    function open(input) {
        currentInput = input;
        var g = parseGregorian(input.value) || todayGregorian();
        var j = toJalali(g.gy, g.gm, g.gd);
        view = { jy: j.jy, jm: j.jm };
        ensurePopover().classList.add('is-open');
        render();
    }

    function close() {
        if (pop) pop.classList.remove('is-open');
        currentInput = null;
    }

    function setGregorian(g) {
        if (!currentInput) return;
        currentInput.value = g.gy + '-' + pad(g.gm) + '-' + pad(g.gd);
        currentInput.dispatchEvent(new Event('change', { bubbles: true }));
        close();
    }

    function clearValue() {
        if (!currentInput) return;
        currentInput.value = '';
        currentInput.dispatchEvent(new Event('change', { bubbles: true }));
        close();
    }

    // ---- events (delegation covers dynamically added inputs) ----
    document.addEventListener('focusin', function (e) {
        var t = e.target;
        if (t && t.classList && t.classList.contains('jalali-date')) {
            e.preventDefault();
            open(t);
        }
    });

    document.addEventListener('click', function (e) {
        var nav = e.target.closest ? e.target.closest('[data-nav]') : null;
        if (nav) {
            var act = nav.getAttribute('data-nav');
            if (act === 'prev') { view.jm--; if (view.jm < 1) { view.jm = 12; view.jy--; } }
            else if (act === 'next') { view.jm++; if (view.jm > 12) { view.jm = 1; view.jy++; } }
            else if (act === 'prev-year') { view.jy--; }
            else if (act === 'next-year') { view.jy++; }
            render();
            return;
        }
        var day = e.target.closest ? e.target.closest('[data-day]') : null;
        if (day) {
            var g = toGregorian(view.jy, view.jm, +day.getAttribute('data-day'));
            setGregorian(g);
            return;
        }
        var foot = e.target.closest ? e.target.closest('[data-act]') : null;
        if (foot) {
            if (foot.getAttribute('data-act') === 'today') setGregorian(todayGregorian());
            else clearValue();
        }
    });

    window.addEventListener('resize', function () { if (pop && pop.classList.contains('is-open')) positionPopover(); });
    window.addEventListener('scroll', function () { if (pop && pop.classList.contains('is-open')) positionPopover(); }, true);

    // expose for tests / reuse
    window.JalaliDatePicker = { toJalali: toJalali, toGregorian: toGregorian };
})();