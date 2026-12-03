(function () {
    var input = document.getElementById("searchQuery");
    if (!input) return;
    var form = input.closest ? input.closest("form") : null;
    var resultsList = document.getElementById("results");
    var suggestions = [];
    var activeIndex = -1;

    function escapeRegExp(s) {
        return String(s).replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    }

    // Enter always lands on the paginated results page (/search?q=...).
    // Clicking (or arrow-picking + Enter on) a suggestion opens that product.
    function goToSearchPage(q) {
        q = (q || "").trim();
        if (!q) return;
        window.location.href = "/search?q=" + encodeURIComponent(q);
    }

    // 349000 → «۳۴۹٬۰۰۰ تومان» (Persian digits, grouped).
    function formatPrice(n) {
        n = Number(n || 0);
        if (!n) return "";
        var s;
        try {
            s = n.toLocaleString("fa-IR");
        } catch (e) {
            s = String(n).replace(/\B(?=(\d{3})+(?!\d))/g, "٬");
        }
        return s + " تومان";
    }

    function setActive(idx) {
        activeIndex = idx;
        if (!resultsList) return;
        var items = resultsList.querySelectorAll("li");
        items.forEach(function (li, i) {
            if (i === idx) li.classList.add("active");
            else li.classList.remove("active");
        });
    }

    function render(data, query) {
        if (!resultsList) return;
        resultsList.innerHTML = "";
        suggestions = [];
        activeIndex = -1;

        if (data.results && Array.isArray(data.results) && data.results.length > 0) {
            suggestions = data.results;
            var rx = new RegExp(escapeRegExp(query), "gi");
            data.results.forEach(function (result, idx) {
                var highlighted = String(result.title).replace(rx, function (m) {
                    return '<span class="highlight_search">' + m + "</span>";
                });

                var li = document.createElement("li");
                li.className = "tsr-item";

                var a = document.createElement("a");
                a.href = result.link;
                a.className = "tsr-link";

                var html = "";
                if (result.image) {
                    html += '<span class="tsr-thumb"><img src="' + result.image + '" alt="" loading="lazy"></span>';
                } else {
                    html += '<span class="tsr-thumb tsr-thumb-empty"><i class="icon-search"></i></span>';
                }

                html += '<span class="tsr-body">';
                html += '<span class="tsr-title">' + highlighted + "</span>";

                var prices = "";
                if (result.discount && result.original_price) {
                    prices += '<span class="tsr-discount">' + result.discount + "٪</span>";
                }
                if (result.price) {
                    prices += '<span class="tsr-price">' + formatPrice(result.price) + "</span>";
                }
                if (result.discount && result.original_price) {
                    prices += '<span class="tsr-original">' + formatPrice(result.original_price) + "</span>";
                }
                if (prices) html += '<span class="tsr-prices">' + prices + "</span>";

                html += "</span>";

                a.innerHTML = html;
                a.addEventListener("mouseenter", function () { setActive(idx); });
                li.appendChild(a);
                resultsList.appendChild(li);
            });
        } else if ((query || "").trim().length > 0) {
            resultsList.innerHTML = '<li class="tsr-empty">نتیجه‌ای یافت نشد. برای دیدن همه نتایج اینتر را بزنید.</li>';
        }
    }

    function resolveEnter() {
        if (activeIndex >= 0 && suggestions[activeIndex]) {
            window.location.href = suggestions[activeIndex].link;
        } else {
            goToSearchPage(input.value);
        }
    }

    var debounce;
    input.addEventListener("input", function () {
        var query = this.value;
        clearTimeout(debounce);
        if (!query || query.trim().length === 0) {
            if (resultsList) resultsList.innerHTML = "";
            suggestions = [];
            activeIndex = -1;
            return;
        }
        debounce = setTimeout(function () {
            fetch("/tsearch?q=" + encodeURIComponent(query))
                .then(function (response) { return response.json(); })
                .then(function (data) {
                    if (input.value !== query) return; // stale response
                    render(data, query);
                })
                .catch(function (error) {
                    console.error("Error:", error);
                });
        }, 200);
    });

    input.addEventListener("keydown", function (e) {
        if (e.key === "ArrowDown") {
            if (!suggestions.length) return;
            e.preventDefault();
            var next = (activeIndex + 1) % suggestions.length;
            setActive(next);
            var itemsDown = resultsList.querySelectorAll("li");
            if (itemsDown[next]) itemsDown[next].scrollIntoView({ block: "nearest" });
        } else if (e.key === "ArrowUp") {
            if (!suggestions.length) return;
            e.preventDefault();
            var prev = (activeIndex - 1 + suggestions.length) % suggestions.length;
            setActive(prev);
            var itemsUp = resultsList.querySelectorAll("li");
            if (itemsUp[prev]) itemsUp[prev].scrollIntoView({ block: "nearest" });
        } else if (e.key === "Enter") {
            e.preventDefault();
            resolveEnter();
        } else if (e.key === "Escape") {
            if (resultsList) resultsList.innerHTML = "";
            activeIndex = -1;
        }
    });

    if (form) {
        form.addEventListener("submit", function (e) {
            e.preventDefault();
            resolveEnter();
        });
    }
})();