// Notes App - Modern SPA Implementation
let currentNoteId = null;
let currentSectionId = null;
let currentTodoListId = null;
let isEditing = false;
let originalTitle = '';
let originalContent = '';

document.addEventListener('DOMContentLoaded', function() {
    // Wait for Bootstrap to load
    if (typeof bootstrap === 'undefined') {
        setTimeout(initializeNotes, 100);
    } else {
        initializeNotes();
    }
});

function initializeNotes() {
    setupEventListeners();
    setupAutoSave();
    setupCharacterCount();
    setupModalEventListeners();
    
    // Initialize Bootstrap dropdowns
    setTimeout(() => {
        const dropdownElements = document.querySelectorAll('[data-bs-toggle="dropdown"]');
        dropdownElements.forEach(element => {
            if (typeof bootstrap !== 'undefined') {
                new bootstrap.Dropdown(element);
            }
        });
    }, 200);
}

function setupEventListeners() {
    // Edit button
    document.getElementById('edit-btn').addEventListener('click', function() {
        enterEditMode();
    });

    // Save button
    document.getElementById('save-btn').addEventListener('click', function() {
        saveNote();
    });

    // Cancel button
    document.getElementById('cancel-btn').addEventListener('click', function() {
        cancelEdit();
    });

    // Create section button
    document.getElementById('create-section-btn').addEventListener('click', function() {
        createSection();
    });

    // Create todo list button
    document.getElementById('create-todo-list-btn').addEventListener('click', function() {
        createTodoList();
    });

    // Save todo list button
    document.getElementById('save-todo-list-btn').addEventListener('click', function() {
        saveTodoListModal();
    });

    // Save todo item button
    document.getElementById('save-todo-item-btn').addEventListener('click', function() {
        saveTodoItemModal();
    });

    // Delete current note button
    document.getElementById('delete-current-note-btn').addEventListener('click', function(e) {
        e.preventDefault();
        deleteCurrentNote();
    });

    // Modal buttons
    document.getElementById('save-section-btn').addEventListener('click', function() {
        saveSectionModal();
    });

    document.getElementById('save-note-btn').addEventListener('click', function() {
        saveNoteModal();
    });

    // Event delegation for dynamically created elements
    document.addEventListener('click', function(e) {
        // Note links
        if (e.target.closest('.note-link')) {
            const noteId = e.target.closest('.note-link').dataset.noteId;
            loadNote(noteId);
        }
        
        // Section toggle
        if (e.target.closest('.section-toggle')) {
            const sectionId = e.target.closest('.section-toggle').dataset.sectionId;
            toggleSection(sectionId);
        }
        
        // Section edit
        if (e.target.closest('.section-edit-btn')) {
            e.preventDefault();
            const btn = e.target.closest('.section-edit-btn');
            const sectionId = btn.dataset.sectionId;
            const sectionName = btn.dataset.sectionName;
            editSection(sectionId, sectionName);
        }
        
        // Note create
        if (e.target.closest('.note-create-btn')) {
            e.preventDefault();
            const sectionId = e.target.closest('.note-create-btn').dataset.sectionId;
            createNote(sectionId);
        }
        
        // Section delete
        if (e.target.closest('.section-delete-btn')) {
            e.preventDefault();
            const sectionId = e.target.closest('.section-delete-btn').dataset.sectionId;
            deleteSection(sectionId);
        }
        
        // Todo list toggle
        if (e.target.closest('.todo-list-toggle')) {
            const todoListId = e.target.closest('.todo-list-toggle').dataset.todoListId;
            toggleTodoList(todoListId);
        }
        
        // Todo item create
        if (e.target.closest('.todo-item-create-btn')) {
            e.preventDefault();
            const todoListId = e.target.closest('.todo-item-create-btn').dataset.todoListId;
            createTodoItem(todoListId);
        }
        
        // Todo list delete
        if (e.target.closest('.todo-list-delete-btn')) {
            e.preventDefault();
            const todoListId = e.target.closest('.todo-list-delete-btn').dataset.todoListId;
            deleteTodoList(todoListId);
        }
        
        // Todo item delete
        if (e.target.closest('.todo-item-delete-btn')) {
            e.preventDefault();
            const itemId = e.target.closest('.todo-item-delete-btn').dataset.itemId;
            deleteTodoItem(itemId);
        }
        
        // Todo checkbox toggle
        if (e.target.classList.contains('todo-checkbox')) {
            const itemId = e.target.dataset.itemId;
            const completed = e.target.checked;
            toggleTodoItem(itemId, completed);
        }
    });

    // Keyboard shortcuts
    document.addEventListener('keydown', function(e) {
        if (e.ctrlKey && e.key === 's' && isEditing) {
            e.preventDefault();
            saveNote();
        }
        if (e.key === 'Escape' && isEditing) {
            cancelEdit();
        }
    });
}

function setupAutoSave() {
    let autoSaveTimeout;
    const contentEditor = document.getElementById('edit-content');
    const titleEditor = document.getElementById('edit-title');
    
    function scheduleAutoSave() {
        clearTimeout(autoSaveTimeout);
        autoSaveTimeout = setTimeout(() => {
            if (isEditing && currentNoteId) {
                autoSaveNote();
            }
        }, 3000); // Auto-save after 3 seconds of inactivity
    }

    contentEditor.addEventListener('input', scheduleAutoSave);
    titleEditor.addEventListener('input', scheduleAutoSave);
}

function setupCharacterCount() {
    const contentEditor = document.getElementById('edit-content');
    const charCount = document.getElementById('char-count');
    
    contentEditor.addEventListener('input', function() {
        const count = this.value.length;
        charCount.textContent = `${count} characters`;
    });
}

// Load and display a note
function loadNote(noteId) {
    fetch(`/notes/api/notes/${noteId}`)
        .then(response => response.json())
        .then(data => {
            if (data.error) {
                showError('Error loading note: ' + data.error);
                return;
            }
            
            currentNoteId = data.id;
            originalTitle = data.header;
            originalContent = data.content;
            
            // Update UI
            document.getElementById('note-title').textContent = data.header;
            document.getElementById('note-content').textContent = data.content;
            
            // Show note viewer, hide welcome screen
            document.getElementById('welcome-screen').style.display = 'none';
            document.getElementById('note-viewer').style.display = 'flex';
            
            // Update active note in sidebar
            document.querySelectorAll('.note-item').forEach(item => {
                item.classList.remove('active');
            });
            document.querySelector(`[data-note-id="${noteId}"]`).classList.add('active');
            
            // Exit edit mode if we were editing
            if (isEditing) {
                exitEditMode();
            }
        })
        .catch(error => {
            console.error('Error loading note:', error);
            showError('Failed to load note');
        });
}

// Enter edit mode
function enterEditMode() {
    isEditing = true;
    
    // Populate edit fields
    document.getElementById('edit-title').value = originalTitle;
    document.getElementById('edit-content').value = originalContent;
    
    // Update character count
    document.getElementById('char-count').textContent = `${originalContent.length} characters`;
    
    // Toggle UI elements
    document.getElementById('note-display').style.display = 'none';
    document.getElementById('note-editor').style.display = 'block';
    document.getElementById('edit-btn').style.display = 'none';
    document.getElementById('save-btn').style.display = 'inline-block';
    document.getElementById('cancel-btn').style.display = 'inline-block';
    
    // Focus on content editor
    document.getElementById('edit-content').focus();
}

// Exit edit mode
function exitEditMode() {
    isEditing = false;
    
    // Toggle UI elements
    document.getElementById('note-display').style.display = 'block';
    document.getElementById('note-editor').style.display = 'none';
    document.getElementById('edit-btn').style.display = 'inline-block';
    document.getElementById('save-btn').style.display = 'none';
    document.getElementById('cancel-btn').style.display = 'none';
}

// Save note
function saveNote() {
    const title = document.getElementById('edit-title').value.trim();
    const content = document.getElementById('edit-content').value;
    
    if (!title) {
        showError('Note title is required');
        return;
    }
    
    const data = {
        header: title,
        content: content
    };
    
    fetch(`/notes/api/notes/${currentNoteId}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error saving note: ' + data.error);
            return;
        }
        
        if (data.success) {
            // Update the display with saved data
            originalTitle = data.note.header;
            originalContent = data.note.content;
            
            document.getElementById('note-title').textContent = data.note.header;
            document.getElementById('note-content').textContent = data.note.content;
            
            // Update sidebar item
            const noteItem = document.querySelector(`[data-note-id="${currentNoteId}"]`);
            if (noteItem) {
                noteItem.querySelector('.fw-bold').textContent = data.note.header;
                noteItem.querySelector('.note-preview').textContent = data.note.content;
            }
            
            exitEditMode();
            showSuccess('Note saved successfully');
        }
    })
    .catch(error => {
        console.error('Error saving note:', error);
        showError('Failed to save note');
    });
}

// Auto-save note (silent save)
function autoSaveNote() {
    const title = document.getElementById('edit-title').value.trim();
    const content = document.getElementById('edit-content').value;
    
    if (!title || (title === originalTitle && content === originalContent)) {
        return; // No changes to save
    }
    
    const data = {
        header: title,
        content: content
    };
    
    fetch(`/notes/api/notes/${currentNoteId}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(data => {
        if (data.success) {
            originalTitle = data.note.header;
            originalContent = data.note.content;
            
            // Show subtle indication of auto-save
            showInfo('Auto-saved', 1000);
        }
    })
    .catch(error => {
        console.error('Auto-save failed:', error);
    });
}

// Cancel edit
function cancelEdit() {
    const title = document.getElementById('edit-title').value.trim();
    const content = document.getElementById('edit-content').value;
    
    if (title !== originalTitle || content !== originalContent) {
        if (!confirm('You have unsaved changes. Are you sure you want to cancel?')) {
            return;
        }
    }
    
    exitEditMode();
}

// Delete current note
function deleteCurrentNote() {
    if (!currentNoteId) return;
    
    if (!confirm('Are you sure you want to delete this note?')) {
        return;
    }
    
    fetch(`/notes/api/notes/${currentNoteId}`, {
        method: 'DELETE'
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error deleting note: ' + data.error);
            return;
        }
        
        if (data.success) {
            // Remove from sidebar
            const noteItem = document.querySelector(`[data-note-id="${currentNoteId}"]`);
            if (noteItem) {
                noteItem.remove();
            }
            
            // Clear main area
            currentNoteId = null;
            document.getElementById('note-viewer').style.display = 'none';
            document.getElementById('welcome-screen').style.display = 'block';
            
            showSuccess('Note deleted successfully');
            
            // Update section note count
            updateSectionNoteCount();
        }
    })
    .catch(error => {
        console.error('Error deleting note:', error);
        showError('Failed to delete note');
    });
}

// Section management
function createSection() {
    currentSectionId = null;
    document.getElementById('sectionModalTitle').textContent = 'Create Section';
    document.getElementById('section-name').value = '';
    new bootstrap.Modal(document.getElementById('sectionModal')).show();
}

function editSection(sectionId, currentName) {
    currentSectionId = sectionId;
    document.getElementById('sectionModalTitle').textContent = 'Edit Section';
    document.getElementById('section-name').value = currentName;
    new bootstrap.Modal(document.getElementById('sectionModal')).show();
}

function saveSectionModal() {
    const sectionName = document.getElementById('section-name').value.trim();
    
    if (!sectionName) {
        showError('Section name is required');
        return;
    }
    
    const data = { name: sectionName };
    const url = currentSectionId 
        ? `/notes/api/sections/${currentSectionId}`
        : '/notes/api/sections';
    const method = currentSectionId ? 'PUT' : 'POST';
    
    fetch(url, {
        method: method,
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error saving section: ' + data.error);
            return;
        }
        
        if (data.success) {
            bootstrap.Modal.getInstance(document.getElementById('sectionModal')).hide();
            showSuccess(currentSectionId ? 'Section updated successfully' : 'Section created successfully');
            
            // Reload page to show updated sections
            window.location.reload();
        }
    })
    .catch(error => {
        console.error('Error saving section:', error);
        showError('Failed to save section');
    });
}

function deleteSection(sectionId) {
    if (!confirm('Are you sure you want to delete this section? All notes in this section will also be deleted.')) {
        return;
    }
    
    fetch(`/notes/api/sections/${sectionId}`, {
        method: 'DELETE'
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error deleting section: ' + data.error);
            return;
        }
        
        if (data.success) {
            showSuccess('Section deleted successfully');
            window.location.reload();
        }
    })
    .catch(error => {
        console.error('Error deleting section:', error);
        showError('Failed to delete section');
    });
}

// Note creation
function createNote(sectionId) {
    currentSectionId = sectionId;
    document.getElementById('new-note-title').value = '';
    document.getElementById('new-note-content').value = '';
    new bootstrap.Modal(document.getElementById('noteModal')).show();
}

function saveNoteModal() {
    const titleElement = document.getElementById('new-note-title');
    const contentElement = document.getElementById('new-note-content');
    
    console.log('Title element:', titleElement);
    console.log('Content element:', contentElement);
    console.log('Title value raw:', titleElement ? titleElement.value : 'NULL');
    console.log('Content value raw:', contentElement ? contentElement.value : 'NULL');
    
    const title = titleElement ? titleElement.value.trim() : '';
    const content = contentElement ? contentElement.value : '';
    
    console.log('Title after trim:', title);
    console.log('Content after processing:', content);
    console.log('Current section ID:', currentSectionId);
    
    if (!title) {
        showError('Note title is required');
        return;
    }
    
    if (!currentSectionId) {
        showError('Section ID is missing');
        return;
    }
    
    const data = {
        section_id: parseInt(currentSectionId),
        header: title,
        content: content
    };
    
    console.log('Sending note data:', data);
    console.log('JSON payload:', JSON.stringify(data));
    
    fetch('/notes/api/notes', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error creating note: ' + data.error);
            return;
        }
        
        if (data.success) {
            bootstrap.Modal.getInstance(document.getElementById('noteModal')).hide();
            showSuccess('Note created successfully');
            
            // Add the new note to the sidebar
            addNoteToSidebar(data.note);
            
            // Load the new note
            loadNote(data.note.id);
        }
    })
    .catch(error => {
        console.error('Error creating note:', error);
        showError('Failed to create note');
    });
}

// Utility functions
function toggleSection(sectionId) {
    const notesContainer = document.getElementById(`section-${sectionId}-notes`);
    if (notesContainer.style.display === 'none') {
        notesContainer.style.display = 'block';
    } else {
        notesContainer.style.display = 'none';
    }
}

function addNoteToSidebar(note) {
    const sectionNotes = document.getElementById(`section-${note.section_id}-notes`);
    
    // Remove "No notes yet" message if present
    const noNotesMsg = sectionNotes.querySelector('.text-muted.small');
    if (noNotesMsg && noNotesMsg.textContent.includes('No notes yet')) {
        noNotesMsg.remove();
    }
    
    // Create new note element
    const noteElement = document.createElement('div');
    noteElement.className = 'note-item p-2 border-bottom';
    noteElement.setAttribute('data-note-id', note.id);
    noteElement.onclick = () => loadNote(note.id);
    
    const date = new Date(note.created_at).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric'
    });
    
    noteElement.innerHTML = `
        <div class="fw-bold">${escapeHtml(note.header)}</div>
        <div class="note-preview text-muted small">${escapeHtml(note.content)}</div>
        <small class="text-muted">${date}</small>
    `;
    
    sectionNotes.appendChild(noteElement);
    updateSectionNoteCount();
}

function updateSectionNoteCount() {
    document.querySelectorAll('.section-card').forEach(sectionCard => {
        const noteCount = sectionCard.querySelectorAll('.note-item').length;
        const countElement = sectionCard.querySelector('.text-muted');
        if (countElement) {
            countElement.textContent = `(${noteCount} notes)`;
        }
    });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Notification functions
function showError(message) {
    showNotification(message, 'danger');
}

function showSuccess(message) {
    showNotification(message, 'success');
}

function showInfo(message, duration = 3000) {
    showNotification(message, 'info', duration);
}

function showNotification(message, type, duration = 3000) {
    // Remove existing notifications
    document.querySelectorAll('.notification').forEach(n => n.remove());
    
    const notification = document.createElement('div');
    notification.className = `alert alert-${type} notification position-fixed fade-in`;
    notification.style.cssText = 'top: 20px; right: 20px; z-index: 9999; min-width: 300px;';
    notification.textContent = message;
    
    // Add close button
    const closeBtn = document.createElement('button');
    closeBtn.type = 'button';
    closeBtn.className = 'btn-close';
    closeBtn.onclick = () => notification.remove();
    notification.appendChild(closeBtn);
    
    document.body.appendChild(notification);
    
    // Auto-remove after duration
    setTimeout(() => {
        if (notification.parentNode) {
            notification.remove();
        }
    }, duration);
}

function setupModalEventListeners() {
    // Section modal handling
    const sectionModal = document.getElementById('sectionModal');
    const sectionName = document.getElementById('section-name');
    
    if (sectionModal && sectionName) {
        sectionModal.addEventListener('shown.bs.modal', function() {
            sectionName.focus();
        });

        sectionName.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                saveSectionModal();
            }
        });
    }

    // Note modal handling
    const noteModal = document.getElementById('noteModal');
    const newNoteTitle = document.getElementById('new-note-title');
    const newNoteContent = document.getElementById('new-note-content');
    
    if (noteModal && newNoteTitle && newNoteContent) {
        noteModal.addEventListener('shown.bs.modal', function() {
            newNoteTitle.focus();
        });

        newNoteTitle.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                newNoteContent.focus();
            }
        });
    }

    // Todo list modal handling
    const todoListModal = document.getElementById('todoListModal');
    const todoListName = document.getElementById('todo-list-name');
    
    if (todoListModal && todoListName) {
        todoListModal.addEventListener('shown.bs.modal', function() {
            todoListName.focus();
        });

        todoListName.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                saveTodoListModal();
            }
        });
    }

    // Todo item modal handling
    const todoItemModal = document.getElementById('todoItemModal');
    const todoItemContent = document.getElementById('todo-item-content');
    
    if (todoItemModal && todoItemContent) {
        todoItemModal.addEventListener('shown.bs.modal', function() {
            todoItemContent.focus();
        });

        todoItemContent.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                saveTodoItemModal();
            }
        });
    }
}

// Todo List Functions
function createTodoList() {
    document.getElementById('todo-list-name').value = '';
    new bootstrap.Modal(document.getElementById('todoListModal')).show();
}

function saveTodoListModal() {
    const name = document.getElementById('todo-list-name').value.trim();
    
    if (!name) {
        showError('Todo list name is required');
        return;
    }
    
    const data = { name: name };
    
    fetch('/notes/api/todo-lists', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error creating todo list: ' + data.error);
            return;
        }
        
        if (data.success) {
            bootstrap.Modal.getInstance(document.getElementById('todoListModal')).hide();
            showSuccess('Todo list created successfully');
            window.location.reload();
        }
    })
    .catch(error => {
        console.error('Error creating todo list:', error);
        showError('Failed to create todo list');
    });
}

function createTodoItem(todoListId) {
    currentTodoListId = todoListId;
    document.getElementById('todo-item-content').value = '';
    new bootstrap.Modal(document.getElementById('todoItemModal')).show();
}

function saveTodoItemModal() {
    const content = document.getElementById('todo-item-content').value.trim();
    
    if (!content) {
        showError('Todo item content is required');
        return;
    }
    
    const data = {
        todo_list_id: parseInt(currentTodoListId),
        content: content
    };
    
    fetch('/notes/api/todo-items', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error creating todo item: ' + data.error);
            return;
        }
        
        if (data.success) {
            bootstrap.Modal.getInstance(document.getElementById('todoItemModal')).hide();
            showSuccess('Todo item added successfully');
            window.location.reload();
        }
    })
    .catch(error => {
        console.error('Error creating todo item:', error);
        showError('Failed to create todo item');
    });
}

function toggleTodoList(todoListId) {
    const itemsContainer = document.getElementById(`todo-list-${todoListId}-items`);
    if (itemsContainer.style.display === 'none') {
        itemsContainer.style.display = 'block';
    } else {
        itemsContainer.style.display = 'none';
    }
}

function toggleTodoItem(itemId, completed) {
    const todoItem = document.querySelector(`[data-item-id="${itemId}"]`);
    const content = todoItem.querySelector('.todo-content').textContent;
    
    const data = { 
        completed: completed,
        content: content
    };
    
    fetch(`/notes/api/todo-items/${itemId}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error updating todo item: ' + data.error);
            return;
        }
        
        if (data.success) {
            const todoItem = document.querySelector(`[data-item-id="${itemId}"]`);
            const contentSpan = todoItem.querySelector('.todo-content');
            
            if (completed) {
                contentSpan.classList.add('text-decoration-line-through', 'text-muted');
            } else {
                contentSpan.classList.remove('text-decoration-line-through', 'text-muted');
            }
        }
    })
    .catch(error => {
        console.error('Error updating todo item:', error);
        showError('Failed to update todo item');
    });
}

function deleteTodoList(todoListId) {
    if (!confirm('Are you sure you want to delete this todo list? All items in this list will also be deleted.')) {
        return;
    }
    
    fetch(`/notes/api/todo-lists/${todoListId}`, {
        method: 'DELETE'
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error deleting todo list: ' + data.error);
            return;
        }
        
        if (data.success) {
            showSuccess('Todo list deleted successfully');
            window.location.reload();
        }
    })
    .catch(error => {
        console.error('Error deleting todo list:', error);
        showError('Failed to delete todo list');
    });
}

function deleteTodoItem(itemId) {
    if (!confirm('Are you sure you want to delete this todo item?')) {
        return;
    }
    
    fetch(`/notes/api/todo-items/${itemId}`, {
        method: 'DELETE'
    })
    .then(response => response.json())
    .then(data => {
        if (data.error) {
            showError('Error deleting todo item: ' + data.error);
            return;
        }
        
        if (data.success) {
            const todoItem = document.querySelector(`[data-item-id="${itemId}"]`);
            if (todoItem) {
                todoItem.remove();
            }
            showSuccess('Todo item deleted successfully');
        }
    })
    .catch(error => {
        console.error('Error deleting todo item:', error);
        showError('Failed to delete todo item');
    });
}