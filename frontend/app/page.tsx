import About from "@/components/landing/About";
import Contact from "@/components/landing/Contact";
import Footer from "@/components/landing/Footer";
import Hero from "@/components/landing/Hero";
import Invitation from "@/components/landing/Invitation";
import Navbar from "@/components/landing/Navbar";
import Pricing from "@/components/landing/Pricing";
import Skills from "@/components/landing/Skills";

export default function LandingPage() {
  return (
    <div className="min-h-screen flex flex-col">
      <Navbar />
      <main className="flex-1">
        <Hero />
        <About />
        <Pricing />
        <Invitation />
        <Skills />
        <Contact />
      </main>
      <Footer />
    </div>
  );
}
