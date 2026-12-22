<template>
  <div class="home-app">
    <!-- Ambient blue & pink pastel orbs -->
    <div class="deco-circle deco-circle--blue"></div>
    <div class="deco-circle deco-circle--pink"></div>
    <div class="deco-circle deco-circle--center"></div>

    <!-- Main content -->
    <main class="page animate__animated animate__fadeIn">
      <div class="hero">
        <!-- Top pill badge -->
        <div class="hero__badge">
          <span class="hero__badge-dot hero__badge-dot--blue"></span>
          <span>NANNA · VISUAL ARCHIVE</span>
          <span class="hero__badge-dot hero__badge-dot--pink"></span>
        </div>

        <!-- Redesigned two-tier blue & pink title lockup -->
        <h1 class="title">
          <span class="title__eyebrow" aria-hidden="true">✦ ─── ✦</span>
          <span class="title__wordmark">
            <span class="title__main">Nana</span>
            <span class="title__sparkle" aria-hidden="true">✦</span>
          </span>
          <span class="title__sub-row">
            <span class="title__line title__line--left"></span>
            <span class="title__sub">Gallery</span>
            <span class="title__line title__line--right"></span>
          </span>
        </h1>

        <p class="tagline">
          Collected frames, soft skies &amp; sakura-tinted memories
        </p>

        <div class="cta animate__animated animate__fadeInUp" style="animation-delay: 0.2s">
          <div class="cta-ring">
            <el-button type="primary" size="large" round class="cta-btn" @click="goGallery">
              <span>Explore Gallery</span>
              <span class="cta-btn__arrow">→</span>
            </el-button>
          </div>
        </div>
      </div>
    </main>

    <!-- Bottom disclaimer -->
    <footer class="disclaimer animate__animated animate__fadeIn" style="animation-delay: 0.35s">
      <p>
        All images are sourced from the internet for non-commercial, personal use only.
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

<script setup>
import { useRouter } from 'vue-router'

const router = useRouter()

function goGallery() {
  router.push({ name: 'gallery' })
}
</script>

<style lang="scss" scoped>
$blue: #7ec8e3;
$blue-deep: #52a7c9;
$lavender: #b39ddb;
$pink: #ffb6d9;
$pink-deep: #ff7eb9;
$text: #4a3f5c;
$muted: #8b7a9e;

.home-app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  position: relative;
  overflow: hidden;
  font-family: 'Plus Jakarta Sans', 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

// Ambient pastel glow orbs
.deco-circle {
  position: fixed;
  border-radius: 50%;
  filter: blur(85px);
  z-index: 0;
  pointer-events: none;

  &--blue {
    width: 440px;
    height: 440px;
    background: $blue;
    opacity: 0.38;
    top: -130px;
    left: -110px;
  }

  &--pink {
    width: 410px;
    height: 410px;
    background: $pink;
    opacity: 0.4;
    bottom: -110px;
    right: -100px;
  }

  &--center {
    width: 340px;
    height: 340px;
    background: linear-gradient(135deg, rgba(126, 200, 227, 0.25), rgba(255, 182, 217, 0.28));
    opacity: 0.65;
    top: 22%;
    left: 50%;
    transform: translateX(-50%);
  }
}

.page {
  flex: 1;
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  max-width: 920px;
  margin: 0 auto;
  padding: 48px 24px 32px;
}

.hero {
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-top: -4vh;

  &__badge {
    display: inline-flex;
    align-items: center;
    padding: 7px 18px;
    margin-bottom: 26px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 2.6px;
    color: #6a5a82;
    background: rgba(255, 255, 255, 0.78);
    border: 1px solid rgba(196, 178, 226, 0.45);
    border-radius: 999px;
    box-shadow: 0 6px 20px rgba(126, 200, 227, 0.14);
    backdrop-filter: blur(10px);
  }

  &__badge-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;

    &--blue {
      background: $blue-deep;
      margin-right: 10px;
      box-shadow: 0 0 8px rgba(82, 167, 201, 0.6);
    }

    &--pink {
      background: $pink-deep;
      margin-left: 10px;
      box-shadow: 0 0 8px rgba(255, 126, 185, 0.6);
    }
  }
}

.title {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin: 0;

  &__eyebrow {
    font-size: 12px;
    letter-spacing: 4px;
    margin-bottom: 6px;
    background: linear-gradient(90deg, $blue-deep, $pink-deep);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    opacity: 0.75;
  }

  &__wordmark {
    position: relative;
    display: inline-flex;
    align-items: flex-start;
  }

  &__main {
    font-size: clamp(66px, 12vw, 104px);
    font-weight: 800;
    letter-spacing: -1.5px;
    line-height: 1.02;
    padding: 0 6px;
    background: linear-gradient(125deg, $blue-deep 0%, $lavender 48%, $pink-deep 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    filter: drop-shadow(0 10px 24px rgba(255, 142, 199, 0.22));
  }

  &__sparkle {
    font-size: clamp(18px, 2.5vw, 24px);
    margin-top: 8px;
    margin-left: 2px;
    color: $pink-deep;
    text-shadow: 0 2px 10px rgba(255, 126, 185, 0.45);
  }

  &__sub-row {
    display: flex;
    align-items: center;
    justify-content: center;
    margin-top: 8px;
    width: 100%;
  }

  &__line {
    width: clamp(36px, 7vw, 68px);
    height: 1.5px;
    border-radius: 2px;

    &--left {
      margin-right: 14px;
      background: linear-gradient(90deg, rgba(82, 167, 201, 0), rgba(82, 167, 201, 0.65));
    }

    &--right {
      margin-left: 14px;
      background: linear-gradient(90deg, rgba(255, 126, 185, 0.65), rgba(255, 126, 185, 0));
    }
  }

  &__sub {
    font-family: 'Playfair Display', Georgia, 'Times New Roman', serif;
    font-style: italic;
    font-weight: 600;
    font-size: clamp(24px, 3.6vw, 34px);
    letter-spacing: 2.5px;
    background: linear-gradient(90deg, $blue-deep 0%, $pink-deep 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }
}

.tagline {
  margin-top: 22px;
  font-size: 15px;
  color: $muted;
  letter-spacing: 0.5px;
  max-width: 440px;
  line-height: 1.65;
}

.cta {
  margin-top: 44px;
  display: flex;
  justify-content: center;
}

.cta-ring {
  padding: 5px;
  border-radius: 999px;
  background: linear-gradient(135deg, rgba(126, 200, 227, 0.35), rgba(255, 182, 217, 0.4));
  box-shadow: 0 12px 32px rgba(179, 157, 219, 0.22);
}

.cta-btn {
  padding: 22px 38px !important;
  font-size: 15px !important;
  font-weight: 700 !important;
  letter-spacing: 0.8px;
  background: linear-gradient(130deg, $blue-deep 0%, #9b96e5 50%, $pink-deep 100%) !important;
  border: none !important;
  transition: transform 0.25s ease, box-shadow 0.25s ease, opacity 0.25s ease !important;

  &__arrow {
    margin-left: 8px;
    transition: transform 0.25s ease;
    display: inline-block;
  }

  &:hover {
    opacity: 0.95;
    transform: translateY(-2px);
    box-shadow: 0 12px 26px rgba(255, 126, 185, 0.38);

    .cta-btn__arrow {
      transform: translateX(4px);
    }
  }
}

.disclaimer {
  position: relative;
  z-index: 1;
  text-align: center;
  padding: 20px 24px 28px;
  font-size: 12px;
  line-height: 1.8;
  color: $muted;

  a {
    color: $blue-deep;
    text-decoration: none;
    font-weight: 600;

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
    font-weight: 600;
  }
}
</style>
