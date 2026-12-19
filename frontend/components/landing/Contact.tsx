"use client";

import type { FormEvent } from "react";
import directToWA from "@/lib/directToWa";

export default function Contact() {
  const contact = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const pesan = String(formData.get("message") || "");
    directToWA(pesan);
  };

  return (
    <section id="contact" className="mt-10">
      <div className="py-8 lg:py-16 px-4 mx-auto max-w-3xl">
        <h2 className="mb-4 text-4xl tracking-tight font-extrabold text-center text-gray-900 dark:text-white">
          Contact Us
        </h2>

        <form onSubmit={contact} className="space-y-8">
          <div className="sm:col-span-2">
            <label
              htmlFor="message"
              className="block mb-2 text-sm font-medium text-gray-900 dark:text-gray-400"
            >
              Your message
            </label>
            <textarea
              id="message"
              name="message"
              rows={6}
              className="block p-2.5 w-full text-sm text-gray-900 bg-gray-50 rounded-lg shadow-sm border border-gray-300 focus:ring-primary focus:border-primary dark:bg-gray-700 dark:border-gray-600 dark:placeholder-gray-400 dark:text-white"
              placeholder="Leave a comment..."
            />
          </div>
          <button
            type="submit"
            className="py-3 px-5 text-sm font-medium text-center text-white rounded-lg bg-accent sm:w-fit hover:opacity-90 focus:ring-4 focus:outline-none cursor-pointer"
          >
            Send message
          </button>
        </form>
      </div>
    </section>
  );
}
