(() => {
    const storageKey = "datadex.recentSearches";
    const limit = 5;

    function readSearches() {
        try {
            const searches = JSON.parse(localStorage.getItem(storageKey));
            if (Array.isArray(searches)) {
                return searches.filter(search => search &&
                    typeof search.title === "string" &&
                    typeof search.episode === "string" &&
                    Number.isFinite(search.from)).slice(0, limit);
            }
        } catch {
            // The browser may block storage or contain invalid data.
        }
        return [];
    }

    const result = document.getElementById("search-result-title");
    if (result) {
        const title = result.textContent.trim();
        const episode = result.dataset.episode;
        const from = Number(result.dataset.from);
        if (title && Number.isFinite(from)) {
            const previous = readSearches().filter(search =>
                search.title !== title || search.episode !== episode || search.from !== from);
            try {
                localStorage.setItem(storageKey, JSON.stringify(
                    [{ title, episode, from }, ...previous].slice(0, limit)
                ));
            } catch {
                // A failed save must not interfere with the search result.
            }
        }
    }

    const list = document.getElementById("recent-searches-list");
    if (list) {
        const empty = document.getElementById("recent-searches-empty");
        const numberFormat = new Intl.NumberFormat("fr-FR", { maximumFractionDigits: 1 });
        window.addEventListener("pageshow", () => {
            const searches = readSearches();
            list.replaceChildren();
            for (const { title, episode, from } of searches) {
                const item = document.createElement("li");
                const name = document.createElement("strong");
                name.textContent = title;
                const episodeLabel = episode ? ` · Épisode ${episode}` : "";
                item.append(name, `${episodeLabel} · Scène à ${numberFormat.format(from)} s`);
                list.append(item);
            }
            list.hidden = searches.length === 0;
            empty.hidden = searches.length > 0;
            list.parentElement.hidden = false;
        });
    }
})();
