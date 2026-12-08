<template>
  <div class="app">
    <!-- Decorative circles -->
    <div class="deco-circle deco-circle--blue"></div>
    <div class="deco-circle deco-circle--pink"></div>

    <!-- Main content -->
    <main class="page animate__animated animate__fadeIn">
      <div class="hero">
        <span class="hero__badge">✦ Nanna ✦</span>
        <h1 class="title">
          <span class="title__main">Nana</span>
          <span class="title__sub">Gallery</span>
        </h1>

        <div class="cta animate__animated animate__fadeInUp" style="animation-delay: 0.25s">
          <el-button type="primary" size="large" round @click="goGallery" class="cta-btn">
            View Gallery
          </el-button>
        </div>
      </div>
    </main>

    <!-- Bottom disclaimer -->
    <footer class="disclaimer animate__animated animate__fadeIn" style="animation-delay: 0.4s">
      <p>
        Disclaimer: All images are sourced from the internet for non-commercial, personal use only.
      </p>
      <p>
        For removal requests, please contact
        <a href="mailto:tristanchen22@outlook.com">tristanchen22@outlook.com</a>
        <span class="disclaimer__sep">·</span>
        QQ: <span class="disclaimer__qq">1604528011</span>
      </p>
    </footer>
  </div>
</template>

<script>
export default {
  name: 'App',
  methods: {
    goGallery() {
      // Placeholder until Vue Router is wired up
      console.log('go to gallery')
    }
  }
}
</script>

<style lang="scss">
// Color variables
$blue: #7ec8e3;
$blue-dark: #5ba8c4;
$pink: #ffb6d9;
$pink-dark: #ff8ec7;
$text: #4a3f5c;
$muted: #8b7a9e;

.app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  position: relative;
  overflow: hidden;
}

// Decorative circles
.deco-circle {
  position: fixed;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.35;
  z-index: 0;
  pointer-events: none;

  &--blue {
    width: 420px;
    height: 420px;
    background: $blue;
    top: -120px;
    left: -120px;
  }

  &--pink {
    width: 380px;
    height: 380px;
    background: $pink;
    bottom: -100px;
    right: -100px;
  }
}

// Main content
.page {
  flex: 1;
  position: relative;
  z-index: 1;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  width: 100%;
  max-width: 900px;
  margin: 0 auto;
  padding: clamp(72px, 15vh, 150px) 24px 48px;
}

// Hero section
.hero {
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;

  &__badge {
    display: inline-block;
    padding: 6px 16px;
    margin-bottom: 20px;
    font-size: 13px;
    letter-spacing: 2px;
    color: $pink-dark;
    background: rgba(255, 255, 255, 0.75);
    border: 1px solid rgba(255, 182, 217, 0.45);
    border-radius: 999px;
    backdrop-filter: blur(8px);
  }
}

.title {
  font-size: clamp(48px, 8vw, 72px);
  font-weight: 800;
  letter-spacing: 3px;
  line-height: 1.1;

  &__main {
    background: linear-gradient(135deg, $blue, $pink-dark);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  &__sub {
    margin-left: 14px;
    font-size: clamp(22px, 3vw, 28px);
    color: $pink-dark;
    font-weight: 500;
    letter-spacing: 2px;
  }
}

.tagline {
  margin-top: 16px;
  font-size: 16px;
  color: $muted;
  letter-spacing: 0.8px;
  max-width: 460px;
  line-height: 1.6;
}

.cta {
  margin-top: 170px;
  display: flex;
  justify-content: center;
}

.cta-btn {
  padding: 22px 40px !important;
  font-size: 16px !important;
  font-weight: 600 !important;
  letter-spacing: 1px;
  box-shadow: 0 10px 26px rgba(255, 142, 199, 0.3);
}

// Element Plus gradient button override
.el-button--primary {
  background: linear-gradient(135deg, $blue, $pink-dark) !important;
  border: none !important;
  transition: all 0.3s ease !important;

  &:hover {
    opacity: 0.9;
    transform: translateY(-2px) scale(1.03);
    box-shadow: 0 14px 32px rgba(255, 142, 199, 0.4);
  }
}

// Bottom disclaimer
.disclaimer {
  position: relative;
  z-index: 1;
  text-align: center;
  padding: 20px 24px 28px;
  font-size: 12px;
  line-height: 1.8;
  color: $muted;

  a {
    color: $blue-dark;
    text-decoration: none;
    font-weight: 500;

    &:hover {
      text-decoration: underline;
    }
  }

  &__sep {
    margin: 0 8px;
    opacity: 0.6;
  }

  &__qq {
    color: $text;
    font-weight: 500;
  }
}
</style>
