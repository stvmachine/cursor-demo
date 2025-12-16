const { chromium } = require('playwright');
const path = require('path');
const fs = require('fs');

async function checkPresentation() {
  const browser = await chromium.launch({ headless: false });
  const page = await browser.newPage();
  
  const htmlPath = path.join(__dirname, 'dist', 'slides.html');
  const fileUrl = `file://${htmlPath}`;
  
  console.log(`Opening: ${fileUrl}`);
  await page.goto(fileUrl, { waitUntil: 'networkidle' });
  
  // Wait for slides to load
  await page.waitForTimeout(2000);
  
  // Get total number of slides
  const totalSlides = await page.evaluate(() => {
    const slides = document.querySelectorAll('svg.bespoke-marp-slide');
    return slides.length;
  });
  
  console.log(`\nFound ${totalSlides} slides\n`);
  
  const issues = [];
  
  // Check each slide
  for (let i = 1; i <= totalSlides; i++) {
    // Navigate to slide
    await page.evaluate((slideNum) => {
      // Try to find and click next button until we're on the right slide
      const currentSlide = document.querySelector('svg.bespoke-marp-slide.bespoke-marp-active');
      const currentSlideNum = currentSlide ? parseInt(currentSlide.id) : 0;
      
      if (currentSlideNum < slideNum) {
        // Go forward
        for (let j = currentSlideNum; j < slideNum; j++) {
          const nextBtn = document.querySelector('button[data-bespoke-marp-osc="next"]');
          if (nextBtn) nextBtn.click();
        }
      } else if (currentSlideNum > slideNum) {
        // Go backward
        for (let j = currentSlideNum; j > slideNum; j--) {
          const prevBtn = document.querySelector('button[data-bespoke-marp-osc="prev"]');
          if (prevBtn) prevBtn.click();
        }
      }
    }, i);
    
    await page.waitForTimeout(500);
    
    // Check slide content visibility
    const slideInfo = await page.evaluate((slideNum) => {
      const slide = document.querySelector(`svg#${slideNum}.bespoke-marp-slide.bespoke-marp-active`);
      if (!slide) return null;
      
      const section = slide.querySelector('section');
      if (!section) return null;
      
      const rect = section.getBoundingClientRect();
      const header = section.querySelector('header');
      const footer = section.querySelector('footer');
      const content = Array.from(section.children).filter(
        el => el.tagName !== 'HEADER' && el.tagName !== 'FOOTER'
      );
      
      // Check if content is visible and not cut off
      const contentRects = content.map(el => {
        const r = el.getBoundingClientRect();
        return {
          tag: el.tagName,
          text: el.textContent?.substring(0, 50) || '',
          top: r.top,
          bottom: r.bottom,
          visible: r.top >= 0 && r.bottom <= window.innerHeight
        };
      });
      
      return {
        slideNum,
        title: section.querySelector('h1, h2')?.textContent || 'No title',
        sectionRect: {
          top: rect.top,
          bottom: rect.bottom,
          height: rect.height,
          visibleHeight: Math.min(rect.bottom, window.innerHeight) - Math.max(rect.top, 0)
        },
        header: header ? {
          height: header.getBoundingClientRect().height,
          bottom: header.getBoundingClientRect().bottom
        } : null,
        footer: footer ? {
          height: footer.getBoundingClientRect().height,
          top: footer.getBoundingClientRect().top
        } : null,
        content: contentRects,
        viewportHeight: window.innerHeight
      };
    }, i);
    
    if (slideInfo) {
      console.log(`\nSlide ${i}: ${slideInfo.title}`);
      console.log(`  Section height: ${slideInfo.sectionRect.height.toFixed(0)}px`);
      console.log(`  Visible height: ${slideInfo.sectionRect.visibleHeight.toFixed(0)}px`);
      
      // Check for issues
      const sectionBottom = slideInfo.sectionRect.bottom;
      const viewportBottom = slideInfo.viewportHeight;
      const footerTop = slideInfo.footer?.top || viewportBottom;
      
      if (sectionBottom > viewportBottom - 50) {
        issues.push({
          slide: i,
          title: slideInfo.title,
          issue: `Content extends beyond viewport (bottom: ${sectionBottom.toFixed(0)}px, viewport: ${viewportBottom}px)`
        });
        console.log(`  ⚠️  WARNING: Content may be cut off at bottom`);
      }
      
      // Check if footer overlaps content
      const lastContent = slideInfo.content[slideInfo.content.length - 1];
      if (lastContent && slideInfo.footer && lastContent.bottom > slideInfo.footer.top - 20) {
        issues.push({
          slide: i,
          title: slideInfo.title,
          issue: `Content overlaps with footer (content bottom: ${lastContent.bottom.toFixed(0)}px, footer top: ${slideInfo.footer.top.toFixed(0)}px)`
        });
        console.log(`  ⚠️  WARNING: Content overlaps footer`);
      }
      
      // Check if header overlaps content
      const firstContent = slideInfo.content[0];
      if (firstContent && slideInfo.header && firstContent.top < slideInfo.header.bottom + 10) {
        issues.push({
          slide: i,
          title: slideInfo.title,
          issue: `Content overlaps with header (content top: ${firstContent.top.toFixed(0)}px, header bottom: ${slideInfo.header.bottom.toFixed(0)}px)`
        });
        console.log(`  ⚠️  WARNING: Content overlaps header`);
      }
    }
  }
  
  console.log(`\n\n=== SUMMARY ===`);
  if (issues.length === 0) {
    console.log('✅ No content visibility issues found!');
  } else {
    console.log(`❌ Found ${issues.length} issue(s):\n`);
    issues.forEach(issue => {
      console.log(`Slide ${issue.slide} (${issue.title}):`);
      console.log(`  ${issue.issue}\n`);
    });
  }
  
  // Keep browser open for manual inspection
  console.log('\nBrowser will stay open for 30 seconds for manual inspection...');
  console.log('Press Ctrl+C to close early.\n');
  
  await page.waitForTimeout(30000);
  await browser.close();
}

checkPresentation().catch(console.error);

