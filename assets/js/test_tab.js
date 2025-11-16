$(document).ready(function() {
    $('#usernameForm').on('submit', function(event) {
        event.preventDefault();  // Prevent default form submission

        // Collect form data
        const formData = {
            username: $('#username').val()
        };

        // Send AJAX POST request
        $.ajax({
            type: 'POST',
            url: '/check-username',  // The backend endpoint
            data: JSON.stringify(formData),  // Send data as JSON
            contentType: "application/json",
            success: function(response) {
                // Display server response
                $('#response').html(`
                    <h3>Server Response</h3>
                    <p>${response.message}</p>
                    ${response.email ? `<p>Email: ${response.email}</p>` : ''}
                `);
            },
            error: function(error) {
                console.error('AJAX request failed:', error);
                $('#response').html('<p>Something went wrong!</p>');
            }
        });
    });
});
