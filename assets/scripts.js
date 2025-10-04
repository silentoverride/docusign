import 'htmx.org'

import Alpine from 'alpinejs'

// Add Alpine instance to window object.
window.Alpine = Alpine

// Start Alpine.
Alpine.start()

function profilesApp() {
  return {
    profiles: [],
    init() {
      fetch('/api/profiles')
        .then(response => response.json())
        .then(data => {
          this.profiles = data;
        });
    },
    deleteProfile(profileId) {
      if (confirm('Are you sure you want to delete this profile?')) {
        fetch(`/api/profiles/${profileId}`, {
          method: 'DELETE',
        })
        .then(response => {
          if (response.ok) {
            this.profiles = this.profiles.filter(p => p.id !== profileId);
            // Or re-fetch the list
            // this.init(); 
          } else {
            alert('Failed to delete profile.');
          }
        });
      }
    },
  };
}

function templatesApp() {
  return {
    templates: [],
    init() {
      fetch('/api/templates', {
        headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
      })
        .then(response => response.json())
        .then(data => {
          this.templates = data;
        });
    },
    deleteTemplate(templateId) {
      if (confirm('Are you sure you want to delete this template?')) {
        fetch(`/api/templates/${templateId}`, {
          method: 'DELETE',
          headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        })
        .then(response => {
          if (response.ok) {
            this.templates = this.templates.filter(t => t.id !== templateId);
          } else {
            alert('Failed to delete template.');
          }
        });
      }
    },
  };
}

function formApp(data) {
  return {
    profiles: data.profiles,
    selectedProfileId: '',
    documentFile: null,
    generatedHTML: '',
    fidelity: 0,
    formData: {
      profile_name: '',
      full_name: '',
      residential_address: '',
      phone_number: '',
      // Add all other form fields here
    },
    handleFileUpload(event) {
      this.documentFile = event.target.files[0];
      if (this.documentFile) {
        this.uploadDocument();
      }
    },
    uploadDocument() {
      if (!this.documentFile) {
        alert('Please select a file to upload.');
        return;
      }

      const formData = new FormData();
      formData.append('document', this.documentFile);

      fetch('/api/documents', {
        method: 'POST',
        body: formData,
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        }
      })
      .then(response => {
        // Extract fidelity from a custom header
        this.fidelity = parseFloat(response.headers.get('X-Fidelity-Score'));
        return response.text();
      })
      .then(html => {
        this.generatedHTML = html;
        document.getElementById('html-preview').srcdoc = html;
      })
      .catch(error => {
        console.error('Error:', error);
        alert('Failed to upload document.');
      });
    },
    saveTemplate() {
      const name = prompt("Enter a name for this template:");
      if (name) {
        fetch('/api/templates', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          },
          body: JSON.stringify({
            name: name,
            html: this.generatedHTML,
            fidelity: this.fidelity
          }),
        })
        .then(response => response.json())
        .then(data => {
          if (data.error) {
            alert(`Error: ${data.error}`);
          } else {
            alert('Template saved successfully!');
          }
        })
        .catch(error => {
          console.error('Error:', error);
          alert('Failed to save template.');
        });
      }
    },
    loadProfile() {
      if (this.selectedProfileId) {
        fetch(`/api/profiles/${this.selectedProfileId}`)
          .then(response => response.json())
          .then(data => {
            this.formData = data;
          });
      } else {
        // Clear the form
        this.formData = {
          profile_name: '',
          full_name: '',
          residential_address: '',
          phone_number: '',
        };
      }
    },
    submitForm() {
      let url = '/api/profiles';
      let method = 'POST';

      if (this.selectedProfileId) {
        url = `/api/profiles/${this.selectedProfileId}`;
        method = 'PUT';
      }

      fetch(url, {
        method: method,
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        },
        body: JSON.stringify(this.formData),
      })
      .then(response => response.json())
      .then(data => {
        alert('Profile saved!');
        // Optionally, redirect to the profiles page
        // window.location.href = '/profiles';
      })
      .catch(error => {
        console.error('Error:', error);
        alert('Failed to save profile.');
      });
    },
  };
}
