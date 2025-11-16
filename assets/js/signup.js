$(document).ready(function() {
    const displayMsg = $("#message").data("msg");
    if (displayMsg) {
        $("#message").text(displayMsg).show();
    }
});
