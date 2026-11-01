/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

(function () {
    "use strict";

    function run() {
        var content = document.querySelector("#content main") ||
            document.querySelector("main");
        if (!content) {
            return;
        }
        var paragraphs = content.querySelectorAll("p");
        for (var i = 0; i < paragraphs.length; i++) {
            if (/^\s*Pending spike/.test(paragraphs[i].textContent)) {
                paragraphs[i].classList.add("rk-pending");
            }
        }
    }

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", run);
    } else {
        run();
    }
})();
