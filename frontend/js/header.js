document.addEventListener("DOMContentLoaded", function() {
    const headerHTML = `
    <header class="main-header">
        <div class="header-container">
            <div class="logo" onclick="window.location.href='/projects.html'">Project Tracker</div>
            <nav>
                <a href="/projects.html">Проекты</a>
                <a href="/my-tasks.html">Мои задачи</a>
                <span id="userNameDisplay" style="margin-left: 20px; color: #000000; font-size: 0.9rem; opacity: 0.6;"></span>
                <button onclick="logout()" class="logout-btn">Выйти</button>
            </nav>
        </div>
    </header>
    `;

    // Вставляем шапку в самое начало body
    document.body.insertAdjacentHTML('afterbegin', headerHTML);

    // Отображаем имя пользователя, если оно есть в localStorage
    const name = localStorage.getItem("user_name");
    if (name) {
        document.getElementById("userNameDisplay").textContent = name;
    }
});

function logout() {
    localStorage.clear();
    window.location.href = "/login.html";
}

// Добавляем стили через JavaScript
const styles = `
    * {
        margin: 0;
        padding: 0;
        box-sizing: border-box;
    }

    body {
        font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
        background: #ffffff;
        color: #000000;
    }

    .main-header {
        border-bottom: 1px solid #000000;
        background: #ffffff;
    }

    .header-container {
        max-width: 1200px;
        margin: 0 auto;
        padding: 1rem 2rem;
        display: flex;
        justify-content: space-between;
        align-items: center;
    }

    .logo {
        font-size: 1.2rem;
        font-weight: 500;
        letter-spacing: -0.3px;
        cursor: pointer;
        color: #000000;
        text-decoration: none;
        border: none;
        background: none;
    }

    .logo:hover {
        opacity: 0.6;
    }

    nav {
        display: flex;
        align-items: center;
        gap: 2rem;
    }

    nav a {
        color: #000000;
        text-decoration: none;
        font-size: 0.95rem;
        font-weight: 400;
        border-bottom: 1px solid transparent;
        padding-bottom: 2px;
    }

    nav a:hover {
        border-bottom-color: #000000;
    }

    #userNameDisplay {
        color: #000000 !important;
        font-size: 0.9rem;
        font-weight: 400;
        opacity: 0.6;
    }

    .logout-btn {
        background: none;
        border: 1px solid #000000;
        padding: 0.4rem 1rem;
        font-size: 0.9rem;
        cursor: pointer;
        color: #000000;
        font-family: inherit;
        transition: all 0.2s;
    }

    .logout-btn:hover {
        background: #000000;
        color: #ffffff;
    }
`;

// Создаем и добавляем стили в head
const styleSheet = document.createElement("style");
styleSheet.textContent = styles;
document.head.appendChild(styleSheet);