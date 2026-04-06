import { Injectable, NotFoundException } from '@nestjs/common';
import { PrismaService } from '../prisma/prisma.service';
import { CreateEventDto } from './dto/create-event.dto';
import { UpdateEventDto } from './dto/update-event.dto';
import axios from 'axios';
import * as crypto from 'crypto';

@Injectable()
export class EventsService {
  constructor(private prisma: PrismaService) {}

  async create(dto: CreateEventDto) {
    const event = await this.prisma.event.create({
      data: {
        title: dto.title,
        description: dto.description || '',
        category: dto.category,
        city: dto.city,
        date: new Date(dto.date),
        maxParticipants: dto.maxParticipants,
      },
    });

    this.sendWebhook(event);
    return event;
  }

  private async sendWebhook(event: any) {
    const webhookUrl = process.env.GO_WEBHOOK_URL;
    const secret = process.env.WEBHOOK_SECRET;
    
    if (!webhookUrl || !secret) {
      console.log('Webhook not configured, skipping');
      return;
    }

    const payload = {
      event: 'event.created',
      data: {
        id: event.id,
        title: event.title,
        date: event.date,
      },
    };

    const payloadString = JSON.stringify(payload);
    const signature = crypto.createHmac('sha256', secret).update(payloadString).digest('hex');

    try {
      await axios.post(webhookUrl, payloadString, {
        headers: {
          'Content-Type': 'application/json',
          'X-Api-Key': process.env.API_KEY || 'test-api-key-change-me',
          'X-Webhook-Signature': `sha256=${signature}`
        }
      });
      console.log('Webhook sent to Go service: event ' + event.id);
    } catch (err) {
      console.error('Webhook failed:', err.message);
    }
  }

  async findAll(query: any) {
    const page = parseInt(query.page, 10) || 1;
    const limit = parseInt(query.limit, 10) || 10;
    const skip = (page - 1) * limit;

    const where: any = {};
    if (query.category) {
      where.category = query.category;
    }
    if (query.city) {
      where.city = { contains: query.city, mode: 'insensitive' };
    }

    const orderBy: any = {};
    if (query.sort && query.order) {
      orderBy[query.sort] = query.order;
    } else {
      orderBy['date'] = 'desc';
    }

    const [data, total] = await Promise.all([
      this.prisma.event.findMany({
        where,
        skip,
        take: limit,
        orderBy,
      }),
      this.prisma.event.count({ where }),
    ]);

    return {
      data,
      meta: {
        total,
        page,
        totalPages: Math.ceil(total / limit),
      },
    };
  }

  async findOne(id: number) {
    const event = await this.prisma.event.findUnique({ where: { id } });
    if (!event) throw new NotFoundException('Event not found');
    return event;
  }

  async update(id: number, dto: UpdateEventDto) {
    const event = await this.prisma.event.findUnique({ where: { id } });
    if (!event) throw new NotFoundException('Event not found');

    const data: any = { ...dto };
    if (dto.date) data.date = new Date(dto.date);

    return this.prisma.event.update({
      where: { id },
      data,
    });
  }

  async remove(id: number) {
    const event = await this.prisma.event.findUnique({ where: { id } });
    if (!event) throw new NotFoundException('Event not found');
    await this.prisma.event.delete({ where: { id } });
  }
}
